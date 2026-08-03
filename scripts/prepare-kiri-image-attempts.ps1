param(
    [Parameter(Mandatory = $true)]
    [string]$InputVideo,

    [Parameter(Mandatory = $true)]
    [string]$OutputDirectory,

    [ValidateRange(20, 300)]
    [int]$FrameCount = 300,

    [string]$FfmpegPath = $env:FFMPEG_BIN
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

function Invoke-Checked([string]$Program, [string[]]$Arguments, [string]$Label) {
    & $Program @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "$Label failed with exit code $LASTEXITCODE"
    }
}

$videoPath = Resolve-ExistingFile $InputVideo 'Input video'
if ([string]::IsNullOrWhiteSpace($FfmpegPath)) {
    $ffmpeg = Get-Command 'ffmpeg' -ErrorAction SilentlyContinue
    if (-not $ffmpeg) {
        throw 'ffmpeg is unavailable. Set FFMPEG_BIN or pass -FfmpegPath.'
    }
    $ffmpegPathResolved = $ffmpeg.Source
} else {
    $ffmpegPathResolved = Resolve-ExistingFile $FfmpegPath 'ffmpeg executable'
}

$repoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$selectorSource = Join-Path $repoRoot 'services\reconstruction-service\cmd\frame-selection-plan\main.go'
$outputPath = [System.IO.Path]::GetFullPath($OutputDirectory)
if (Test-Path -LiteralPath $outputPath) {
    $existingItems = @(Get-ChildItem -LiteralPath $outputPath -Force)
    if ($existingItems.Count -gt 0) {
        throw "Output directory must be empty to protect existing attempts: $outputPath"
    }
}

$analysisPath = Join-Path $outputPath 'analysis'
$stabilityPath = Join-Path $outputPath 'stability'
$coveragePath = Join-Path $outputPath 'coverage'
[System.IO.Directory]::CreateDirectory($analysisPath) | Out-Null
[System.IO.Directory]::CreateDirectory($stabilityPath) | Out-Null
[System.IO.Directory]::CreateDirectory($coveragePath) | Out-Null

$previousLocation = Get-Location
try {
    Set-Location -LiteralPath $outputPath

    Invoke-Checked $ffmpegPathResolved @(
        '-hide_banner', '-loglevel', 'warning', '-i', $videoPath,
        '-vf', "scale=480:-2,blurdetect=block_width=32:block_height=32,metadata=print:file='analysis/blur.txt'",
        '-an', '-f', 'null', 'NUL'
    ) 'Blur analysis'

    Invoke-Checked $ffmpegPathResolved @(
        '-hide_banner', '-loglevel', 'warning', '-i', $videoPath,
        '-vf', 'scale=480:-2,vidstabdetect=shakiness=10:accuracy=15:stepsize=6:mincontrast=0.15:fileformat=ascii:result=analysis/motion.trf',
        '-an', '-f', 'null', 'NUL'
    ) 'Motion analysis'

    foreach ($strategy in @('stability', 'coverage')) {
        $strategyPath = Join-Path $outputPath $strategy
        $planPath = Join-Path $strategyPath 'selection-plan.json'
        Invoke-Checked 'go' @(
            'run', $selectorSource,
            '-blur', (Join-Path $analysisPath 'blur.txt'),
            '-motion', (Join-Path $analysisPath 'motion.trf'),
            '-strategy', $strategy,
            '-count', $FrameCount.ToString(),
            '-output', $planPath
        ) "$strategy selection plan"

        $plan = Get-Content -Raw -LiteralPath $planPath | ConvertFrom-Json
        $selectTerms = $plan.frames | ForEach-Object { "eq(n\,$($_.frame))" }
        $selectFilter = 'select=' + ($selectTerms -join '+')
        Invoke-Checked $ffmpegPathResolved @(
            '-hide_banner', '-loglevel', 'warning', '-i', $videoPath,
            '-vf', $selectFilter, '-fps_mode', 'vfr', '-q:v', '1',
            (Join-Path $strategyPath 'frame-%04d.jpg')
        ) "$strategy frame extraction"

        $images = @(Get-ChildItem -LiteralPath $strategyPath -Filter 'frame-*.jpg')
        if ($images.Count -ne $FrameCount) {
            throw "$strategy extraction produced $($images.Count) images; expected $FrameCount"
        }
        Invoke-Checked $ffmpegPathResolved @(
            '-hide_banner', '-loglevel', 'warning', '-framerate', '25',
            '-i', (Join-Path $strategyPath 'frame-%04d.jpg'),
            '-vf', "select='not(mod(n,10))',scale=180:-1,tile=5x6",
            '-frames:v', '1', (Join-Path $strategyPath 'contact-sheet.jpg')
        ) "$strategy contact sheet"
    }
} finally {
    Set-Location $previousLocation
}

$summary = [ordered]@{
    generatedAt = (Get-Date).ToUniversalTime().ToString('o')
    sourceVideo = $videoPath
    frameCountPerAttempt = $FrameCount
    motionSource = 'FFmpeg vidstab optical-flow proxy; no raw gyroscope track was available'
    attempts = @(
        [ordered]@{ strategy = 'stability'; directory = $stabilityPath; uploadGlob = (Join-Path $stabilityPath 'frame-*.jpg') },
        [ordered]@{ strategy = 'coverage'; directory = $coveragePath; uploadGlob = (Join-Path $coveragePath 'frame-*.jpg') }
    )
}
$summary | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $outputPath 'summary.json') -Encoding utf8
$summary | ConvertTo-Json -Depth 5
