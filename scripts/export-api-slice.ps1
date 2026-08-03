param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^[a-z0-9-]+$')]
    [string]$Service,

    [Parameter(Mandatory = $true)]
    [ValidatePattern('^[a-z0-9_]+$')]
    [string]$API,

    [Parameter(Mandatory = $true)]
    [string]$Destination
)

$ErrorActionPreference = 'Stop'
$repositoryRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$serviceRoot = Join-Path $repositoryRoot "services/$Service"
$sliceManifest = Join-Path $serviceRoot "internal/api/$API/${API}_slice.json"

if (-not (Test-Path -LiteralPath $sliceManifest -PathType Leaf)) {
    throw "Unknown API slice '$Service/$API': $sliceManifest was not found."
}

$destinationRoot = [IO.Path]::GetFullPath($Destination)
if ($destinationRoot -eq $repositoryRoot) {
    throw 'Destination cannot be the repository root.'
}
if (Test-Path -LiteralPath $destinationRoot) {
    if (Get-ChildItem -LiteralPath $destinationRoot -Force | Select-Object -First 1) {
        throw "Destination must be empty: $destinationRoot"
    }
} else {
    New-Item -ItemType Directory -Path $destinationRoot | Out-Null
}

$modulePath = (& go list -m -f '{{.Path}}').Trim()
if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($modulePath)) {
    throw 'Unable to resolve the repository Go module.'
}

$targets = @(
    "./services/$Service/internal/api/$API/...",
    "./services/$Service/internal/logic/$API/...",
    "./services/$Service/internal/db/queries/$API/..."
)
$packageRows = & go list -deps -f '{{if not .Standard}}{{.ImportPath}}|{{.Dir}}{{end}}' @targets
if ($LASTEXITCODE -ne 0) {
    throw "The API slice dependency graph does not compile: $Service/$API"
}

$copiedDirectories = [Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
foreach ($row in $packageRows) {
    if ([string]::IsNullOrWhiteSpace($row) -or -not $row.StartsWith("$modulePath/")) {
        continue
    }
    $parts = $row.Split('|', 2)
    $sourceDirectory = [IO.Path]::GetFullPath($parts[1])
    if (-not $sourceDirectory.StartsWith($repositoryRoot + [IO.Path]::DirectorySeparatorChar)) {
        throw "Refusing to export a local package outside the repository: $sourceDirectory"
    }
    if (-not $copiedDirectories.Add($sourceDirectory)) {
        continue
    }

    $relativeDirectory = [IO.Path]::GetRelativePath($repositoryRoot, $sourceDirectory)
    $targetDirectory = Join-Path $destinationRoot $relativeDirectory
    New-Item -ItemType Directory -Path $targetDirectory -Force | Out-Null
    Get-ChildItem -LiteralPath $sourceDirectory -File | ForEach-Object {
        Copy-Item -LiteralPath $_.FullName -Destination (Join-Path $targetDirectory $_.Name)
    }
}

foreach ($moduleFile in @('go.mod', 'go.sum')) {
    $sourceFile = Join-Path $repositoryRoot $moduleFile
    if (Test-Path -LiteralPath $sourceFile -PathType Leaf) {
        Copy-Item -LiteralPath $sourceFile -Destination (Join-Path $destinationRoot $moduleFile)
    }
}

$manifestTargetDirectory = Join-Path $destinationRoot "services/$Service/internal/api/$API"
New-Item -ItemType Directory -Path $manifestTargetDirectory -Force | Out-Null
Copy-Item -LiteralPath $sliceManifest -Destination (Join-Path $manifestTargetDirectory "${API}_slice.json") -Force

Write-Host "Exported $Service/$API and its local dependency closure to $destinationRoot"
Write-Host "Verify with: go test ./services/$Service/internal/api/$API/... ./services/$Service/internal/logic/$API/... ./services/$Service/internal/db/queries/$API/..."
