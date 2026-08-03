param(
    [Parameter(Mandatory = $true)]
    [string]$InputVideo,

    [Parameter(Mandatory = $true)]
    [string]$OutputDirectory,

    [Parameter(Mandatory = $true)]
    [string]$FfmpegPath,

    [ValidateRange(12, 60)]
    [int]$ViewpointCount = 24,

    [ValidateRange(10, 120)]
    [double]$DurationSeconds = 34.86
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
$ffmpeg = Resolve-ExistingFile $FfmpegPath 'FFmpeg executable'
$outputPath = [System.IO.Path]::GetFullPath($OutputDirectory)

if (Test-Path -LiteralPath $outputPath) {
    $existing = @(Get-ChildItem -LiteralPath $outputPath -Force)
    if ($existing.Count -gt 0) {
        throw "Output directory must be empty to protect existing tour assets: $outputPath"
    }
}

$framesPath = Join-Path $outputPath 'frames'
[System.IO.Directory]::CreateDirectory($framesPath) | Out-Null

$frameRate = $ViewpointCount / $DurationSeconds
$invariant = [System.Globalization.CultureInfo]::InvariantCulture
$fps = $frameRate.ToString('0.########', $invariant)

# The iPhone source is 10-bit HLG/Dolby Vision. Convert it to ordinary SDR so
# browsers render the same exposure on every device, then apply restrained
# denoising and sharpening. Metadata is deliberately dropped from all outputs.
$restorationFilter = @(
    "fps=$fps"
    'zscale=t=linear:npl=100'
    'format=gbrpf32le'
    'zscale=p=bt709'
    'tonemap=hable'
    'zscale=t=bt709:m=bt709:r=tv'
    'format=yuv420p'
    'eq=brightness=-0.035:contrast=1.08:saturation=1.05'
    'hqdn3d=0.8:0.8:3:3'
    'unsharp=5:5:0.35:5:5:0'
    'scale=900:1600:flags=lanczos'
) -join ','

Invoke-Checked $ffmpeg @(
    '-hide_banner', '-loglevel', 'warning', '-i', $videoPath,
    '-map_metadata', '-1', '-an', '-vf', $restorationFilter,
    '-frames:v', $ViewpointCount.ToString(),
    '-c:v', 'libwebp', '-quality', '86', '-compression_level', '5',
    (Join-Path $framesPath 'view-%02d.webp')
) 'Viewpoint extraction'

$frames = @(Get-ChildItem -LiteralPath $framesPath -Filter 'view-*.webp' | Sort-Object Name)
if ($frames.Count -ne $ViewpointCount) {
    throw "Expected $ViewpointCount viewpoints but generated $($frames.Count)"
}

$videoFilter = $restorationFilter -replace "fps=$([regex]::Escape($fps)),", '' -replace 'scale=900:1600:flags=lanczos', 'scale=720:1280:flags=lanczos'
Invoke-Checked $ffmpeg @(
    '-hide_banner', '-loglevel', 'warning', '-i', $videoPath,
    '-map_metadata', '-1', '-map_chapters', '-1', '-an', '-vf', $videoFilter,
    '-c:v', 'libx264', '-preset', 'slow', '-crf', '21', '-pix_fmt', 'yuv420p',
    '-movflags', '+faststart', (Join-Path $outputPath 'guided-walk.mp4')
) 'Guided walk export'

$mapPoints = @(
    @(20, 82), @(23, 73), @(27, 63), @(34, 56), @(43, 50), @(54, 46),
    @(66, 45), @(76, 50), @(81, 59), @(78, 70), @(70, 79), @(60, 84),
    @(51, 82), @(58, 75), @(67, 68), @(75, 60), @(69, 52), @(58, 49),
    @(47, 53), @(38, 59), @(31, 66), @(27, 72), @(23, 78), @(20, 84)
)

function Get-Area([int]$Index) {
    if ($Index -le 2) { return 'Front entry' }
    if ($Index -le 8) { return 'Main living area' }
    if ($Index -le 12) { return 'Sleeping room' }
    if ($Index -le 20) { return 'Main living area' }
    return 'Entrance hall'
}

$nodes = for ($index = 0; $index -lt $ViewpointCount; $index++) {
    $number = $index + 1
    $point = if ($index -lt $mapPoints.Count) { $mapPoints[$index] } else { $mapPoints[-1] }
    $capturedAt = [Math]::Round($index / $frameRate, 2)

    [ordered]@{
        id = 'view-{0:d2}' -f $number
        image = '/tours/video-5170-walk/frames/view-{0:d2}.webp' -f $number
        area = Get-Area $index
        capturedAtSeconds = $capturedAt
        previous = if ($index -gt 0) { 'view-{0:d2}' -f $index } else { $null }
        next = if ($index -lt $ViewpointCount - 1) { 'view-{0:d2}' -f ($number + 1) } else { $null }
        map = [ordered]@{ x = $point[0]; y = $point[1] }
    }
}

$manifest = [ordered]@{
    version = 1
    title = 'Private video home walkthrough'
    mode = 'recorded-viewpoints'
    viewpointCount = $ViewpointCount
    durationSeconds = $DurationSeconds
    autoplayVideo = '/tours/video-5170-walk/guided-walk.mp4'
    cover = '/tours/video-5170-walk/cover.webp'
    disclosure = 'Views come from the supplied phone video. Peripheral cover-image edges are AI-completed; navigation frames are restored source frames.'
    privacy = [ordered]@{
        embeddedLocationRemoved = $true
        exactAddressExposed = $false
        audioRemoved = $true
    }
    areas = @('Front entry', 'Main living area', 'Sleeping room', 'Entrance hall')
    nodes = $nodes
}

$manifest | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath (Join-Path $outputPath 'tour-manifest.json') -Encoding utf8

[ordered]@{
    outputDirectory = $outputPath
    viewpointCount = $frames.Count
    guidedWalkBytes = (Get-Item -LiteralPath (Join-Path $outputPath 'guided-walk.mp4')).Length
    locationMetadataRemoved = $true
} | ConvertTo-Json
