param(
    [Parameter(Mandatory = $true)]
    [string]$InputVideo,

    [Parameter(Mandatory = $true)]
    [string]$OutputDirectory,

    [Parameter(Mandatory = $true)]
    [string]$FfmpegPath,

    [ValidateRange(12, 60)]
    [int]$ViewpointCount = 24,

    [ValidateRange(24, 240)]
    [int]$StreetViewpointCount = 120,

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

# The listing cover must remain an exact frame from the supplied recording.
# A frame near the first third of the route gives the clearest main-room view.
$coverFrameIndex = [Math]::Min($frames.Count - 1, [Math]::Max(0, [Math]::Round($frames.Count / 3) - 1))
Copy-Item -LiteralPath $frames[$coverFrameIndex].FullName -Destination (Join-Path $outputPath 'cover.webp') -Force

$videoFilter = $restorationFilter -replace "fps=$([regex]::Escape($fps)),", '' -replace 'scale=900:1600:flags=lanczos', 'scale=720:1280:flags=lanczos'
Invoke-Checked $ffmpeg @(
    '-hide_banner', '-loglevel', 'warning', '-i', $videoPath,
    '-map_metadata', '-1', '-map_chapters', '-1', '-an', '-vf', $videoFilter,
    '-c:v', 'libx264', '-preset', 'slow', '-crf', '21', '-pix_fmt', 'yuv420p',
    '-movflags', '+faststart', (Join-Path $outputPath 'guided-walk.mp4')
) 'Guided walk export'

$streetFramesPath = Join-Path $outputPath 'street-frames'
[System.IO.Directory]::CreateDirectory($streetFramesPath) | Out-Null
$streetFrameRate = $StreetViewpointCount / $DurationSeconds
$streetFps = $streetFrameRate.ToString('0.########', $invariant)
$streetFilter = $restorationFilter -replace "fps=$([regex]::Escape($fps))", "fps=$streetFps" -replace 'scale=900:1600:flags=lanczos', 'scale=540:960:flags=lanczos'
Invoke-Checked $ffmpeg @(
    '-hide_banner', '-loglevel', 'warning', '-i', $videoPath,
    '-map_metadata', '-1', '-an', '-vf', $streetFilter,
    '-frames:v', $StreetViewpointCount.ToString(),
    '-c:v', 'libwebp', '-quality', '82', '-compression_level', '5',
    (Join-Path $streetFramesPath 'point-%03d.webp')
) 'Dense Street View point extraction'

$streetFrames = @(Get-ChildItem -LiteralPath $streetFramesPath -Filter 'point-*.webp' | Sort-Object Name)
if ($streetFrames.Count -ne $StreetViewpointCount) {
    throw "Expected $StreetViewpointCount Street View points but generated $($streetFrames.Count)"
}

$nodes = for ($index = 0; $index -lt $StreetViewpointCount; $index++) {
    $number = $index + 1
    $capturedAtSeconds = [Math]::Round($index / $streetFrameRate, 2)
    $area = if ($capturedAtSeconds -lt 4.4) {
        'Front entry'
    } elseif ($capturedAtSeconds -lt 13.07) {
        'Main living area'
    } elseif ($capturedAtSeconds -lt 18.88) {
        'Sleeping room'
    } elseif ($capturedAtSeconds -lt 30.5) {
        'Main living area'
    } else {
        'Entrance hall'
    }
    [ordered]@{
        id = 'point-{0:d3}' -f $number
        image = '/tours/video-5170-walk/street-frames/point-{0:d3}.webp' -f $number
        area = $area
        capturedAtSeconds = $capturedAtSeconds
        previous = if ($number -gt 1) { 'point-{0:d3}' -f ($number - 1) } else { $null }
        next = if ($number -lt $StreetViewpointCount) { 'point-{0:d3}' -f ($number + 1) } else { $null }
    }
}

# Stage 1 produces auditable source evidence only. The active tour-manifest.json
# is assembled after ChatGPT completes and reviews the spherical panorama nodes;
# do not let a source extraction overwrite that generative manifest.
$manifest = [ordered]@{
    version = 4
    title = 'Private source-image evidence path'
    mode = 'source-evidence'
    viewpointCount = $StreetViewpointCount
    durationSeconds = $DurationSeconds
    cover = '/tours/video-5170-walk/cover.webp'
    disclosure = 'Every visible viewpoint is an exact frame derived from the supplied phone recording. Hold-to-walk navigation follows the recorded camera path. Directions the camera did not capture are not generated or displayed.'
    privacy = [ordered]@{
        embeddedLocationRemoved = $true
        exactAddressExposed = $false
        audioRemoved = $true
    }
    areas = @('Front entry', 'Main living area', 'Sleeping room', 'Entrance hall')
    nodes = $nodes
}

$manifest | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath (Join-Path $outputPath 'source-evidence.json') -Encoding utf8

[ordered]@{
    outputDirectory = $outputPath
    viewpointCount = $frames.Count
    streetViewpointCount = $streetFrames.Count
    guidedWalkBytes = (Get-Item -LiteralPath (Join-Path $outputPath 'guided-walk.mp4')).Length
    coverSourceFrame = $frames[$coverFrameIndex].Name
    sourceEvidenceManifest = 'source-evidence.json'
    locationMetadataRemoved = $true
} | ConvertTo-Json
