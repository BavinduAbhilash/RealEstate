param(
    [Parameter(Mandatory = $true)]
    [string]$InputPly,

    [Parameter(Mandatory = $true)]
    [string]$CamerasJson,

    [Parameter(Mandatory = $true)]
    [string]$OutputDirectory,

    [string]$SplatTransformPath = $env:SPLAT_TRANSFORM_BIN,
    [int]$StartCameraIndex = -1,
    [int]$Gpu = 0,
    [ValidatePattern('^(?:cpu|\d+)$')]
    [string]$CompressionGpu = 'cpu',
    [int]$SHIterations = 20,
    [switch]$UseUncompressedPly
)

$ErrorActionPreference = 'Stop'

function Resolve-ExistingFile([string]$Path, [string]$Label) {
    if ([string]::IsNullOrWhiteSpace($Path)) {
        throw "$Label path is required"
    }
    $resolved = Resolve-Path -LiteralPath $Path -ErrorAction Stop
    if (-not (Test-Path -LiteralPath $resolved.Path -PathType Leaf)) {
        throw "$Label must be a file: $($resolved.Path)"
    }
    return $resolved.Path
}

function Invoke-SplatTransform([string[]]$Arguments) {
    & $script:SplatTransform @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "splat-transform failed with exit code $LASTEXITCODE"
    }
}

$inputPath = Resolve-ExistingFile $InputPly 'Gaussian PLY'
$cameraPath = Resolve-ExistingFile $CamerasJson 'Camera metadata'

if ([string]::IsNullOrWhiteSpace($SplatTransformPath)) {
    $command = Get-Command 'splat-transform' -ErrorAction SilentlyContinue
    if (-not $command) {
        throw 'splat-transform is unavailable. Set SPLAT_TRANSFORM_BIN or pass -SplatTransformPath.'
    }
    $script:SplatTransform = $command.Source
} else {
    $script:SplatTransform = Resolve-ExistingFile $SplatTransformPath 'splat-transform executable'
}

$outputPath = [System.IO.Path]::GetFullPath($OutputDirectory)
[System.IO.Directory]::CreateDirectory($outputPath) | Out-Null

$cameras = @(Get-Content -Raw -LiteralPath $cameraPath | ConvertFrom-Json)
if ($cameras.Count -lt 3) {
    throw "Camera metadata contains only $($cameras.Count) poses; at least 3 are required"
}

if ($StartCameraIndex -lt 0) {
    # The middle-late portion of a walkthrough normally contains the widest,
    # most useful interior overview after the operator has entered the home.
    $StartCameraIndex = [Math]::Floor($cameras.Count * 0.55)
}
if ($StartCameraIndex -lt 0 -or $StartCameraIndex -ge $cameras.Count) {
    throw "Start camera index $StartCameraIndex is outside the 0-$($cameras.Count - 1) range"
}

$start = $cameras[$StartCameraIndex]
$position = @(
    -[double]$start.position[0],
    -[double]$start.position[1],
    [double]$start.position[2]
)
$forward = @(
    -[double]$start.rotation[0][2],
    -[double]$start.rotation[1][2],
    [double]$start.rotation[2][2]
)
$forwardLength = [Math]::Sqrt($forward[0] * $forward[0] + $forward[1] * $forward[1] + $forward[2] * $forward[2])
if ($forwardLength -lt 0.0001) {
    throw 'Selected camera has an invalid forward vector'
}
$forward = @(
    ([double]$forward[0] / $forwardLength),
    ([double]$forward[1] / $forwardLength),
    ([double]$forward[2] / $forwardLength)
)
$target = @(
    ([double]$position[0] + [double]$forward[0] * 3),
    ([double]$position[1] + [double]$forward[1] * 3),
    ([double]$position[2] + [double]$forward[2] * 3)
)

$invariant = [System.Globalization.CultureInfo]::InvariantCulture
$formatVector = {
    param([double[]]$Values)
    return ($Values | ForEach-Object { $_.ToString('0.######', $invariant) }) -join ','
}
$seed = & $formatVector $position
$cameraPosition = $seed
$cameraTarget = & $formatVector $target

$filteredPly = Join-Path $outputPath 'scene-filtered.ply'
$sogPath = Join-Path $outputPath 'scene.sog'
$collisionPath = Join-Path $outputPath 'navigation.voxel.json'
$coverPath = Join-Path $outputPath 'cover.webp'
$settingsPath = Join-Path $outputPath 'settings.json'
$manifestPath = Join-Path $outputPath 'tour-manifest.json'

Invoke-SplatTransform @(
    '-w', '-g', $Gpu.ToString(), $inputPath,
    "--seed-pos=$seed", '--filter-cluster', $filteredPly
)
$viewerModelPath = $filteredPly
if (-not $UseUncompressedPly) {
    Invoke-SplatTransform @(
        '-w', '-g', $CompressionGpu, '-i', $SHIterations.ToString(),
        $filteredPly, $sogPath
    )
    $viewerModelPath = $sogPath
}
Invoke-SplatTransform @(
    '-w', '-g', $Gpu.ToString(), $filteredPly,
    '--voxel-size', '0.1',
    '--voxel-opacity', '0.08',
    '--voxel-external-fill', '1.6',
    '--voxel-carve', '1.6,0.2',
    "--seed-pos=$seed",
    $collisionPath
)
Invoke-SplatTransform @(
    '-w', '-g', $Gpu.ToString(), $filteredPly,
    "--camera-pos=$cameraPosition",
    "--camera-target=$cameraTarget",
    '--camera-fov', '75',
    # The current GPU rasterizer drops large close-range Gaussians at very
    # high output resolutions; 800x600 preserves the complete indoor view.
    '--resolution', '800x600',
    '--background', '0.015,0.025,0.045,1',
    $coverPath
)

$settings = [ordered]@{
    version = 2
    tonemapping = 'neutral'
    highPrecisionRendering = $false
    background = [ordered]@{ color = @(0.015, 0.025, 0.045) }
    postEffectSettings = [ordered]@{
        sharpness = [ordered]@{ enabled = $true; amount = 0.18 }
        bloom = [ordered]@{ enabled = $false; intensity = 1; blurLevel = 2 }
        grading = [ordered]@{ enabled = $true; brightness = 0; contrast = 1.01; saturation = 1.01; tint = @(1, 1, 1) }
        vignette = [ordered]@{ enabled = $false; intensity = 0.5; inner = 0.3; outer = 0.75; curvature = 1 }
        fringing = [ordered]@{ enabled = $false; intensity = 0.5 }
    }
    animTracks = @()
    cameras = @([ordered]@{
        initial = [ordered]@{ position = $position; target = $target; fov = 75 }
    })
    annotations = @()
    startMode = 'default'
}
$settings | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $settingsPath -Encoding utf8

$collisionBinary = Join-Path $outputPath 'navigation.voxel.bin'
$manifest = [ordered]@{
    version = 1
    generatedAt = (Get-Date).ToUniversalTime().ToString('o')
    startCameraIndex = $StartCameraIndex
    cameraPoseCount = $cameras.Count
    assets = [ordered]@{
        gaussianSplat = [ordered]@{ path = (Split-Path -Leaf $viewerModelPath); bytes = (Get-Item -LiteralPath $viewerModelPath).Length }
        collision = [ordered]@{ path = 'navigation.voxel.json'; bytes = (Get-Item -LiteralPath $collisionPath).Length }
        collisionBinary = [ordered]@{ path = 'navigation.voxel.bin'; bytes = (Get-Item -LiteralPath $collisionBinary).Length }
        settings = [ordered]@{ path = 'settings.json'; bytes = (Get-Item -LiteralPath $settingsPath).Length }
        poster = [ordered]@{ path = 'cover.webp'; bytes = (Get-Item -LiteralPath $coverPath).Length }
    }
}
$manifest | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath $manifestPath -Encoding utf8

$manifest | ConvertTo-Json -Depth 8
