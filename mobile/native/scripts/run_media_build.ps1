param(
    [switch]$PrepareOnly,
    [string]$SourceDirectory = (Join-Path $env:TEMP 'animecaos-native-sources'),
    [string]$NdkArchive = (Join-Path $env:TEMP 'android-ndk-r29-linux.zip'),
    [int]$BuildCores = 2
)

$ErrorActionPreference = 'Stop'
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$lockPath = Join-Path $PSScriptRoot '..\media.lock.json'
$imageName = 'animecaos-media-build:ubuntu24.04-meson1.11.0'
$outputDirectory = Join-Path $repoRoot 'mobile\artifacts\native'
$archiveUrl = 'https://dl.google.com/android/repository/android-ndk-r29-linux.zip'
$archiveSha1 = '87e2bb7e9be5d6a1c6cdf5ec40dd4e0c6d07c30b'
$archiveBytes = 783549481

if ($BuildCores -lt 1) {
    throw 'BuildCores must be a positive integer.'
}

$null = New-Item -ItemType Directory -Force -Path $outputDirectory
python (Join-Path $PSScriptRoot 'validate_media_lock.py') --lock $lockPath
if ($LASTEXITCODE -ne 0) { throw 'Media lock validation failed.' }

python (Join-Path $PSScriptRoot 'fetch_media_sources.py') --lock $lockPath --destination $SourceDirectory
if ($LASTEXITCODE -ne 0) { throw 'Pinned source checkout failed.' }

if (-not (Test-Path -LiteralPath $NdkArchive)) {
    curl.exe --fail --location --retry 2 --retry-delay 5 --output $NdkArchive $archiveUrl
    if ($LASTEXITCODE -ne 0) { throw 'NDK download failed.' }
}
$archive = Get-Item -LiteralPath $NdkArchive
$sha1 = (Get-FileHash -LiteralPath $NdkArchive -Algorithm SHA1).Hash.ToLowerInvariant()
if ($archive.Length -ne $archiveBytes -or $sha1 -ne $archiveSha1) {
    throw "NDK archive mismatch; preserving the file for inspection: $NdkArchive"
}

docker info --format '{{.ServerVersion}} {{.OSType}}/{{.Architecture}}' | Out-Host
if ($LASTEXITCODE -ne 0) { throw 'Docker daemon is unavailable.' }
$imageId = docker image inspect $imageName --format '{{.Id}}' 2>$null
if ($LASTEXITCODE -ne 0) {
    docker build --platform linux/amd64 -f (Join-Path $PSScriptRoot '..\Dockerfile') -t $imageName (Join-Path $PSScriptRoot '..')
    if ($LASTEXITCODE -ne 0) { throw 'Pinned media build container failed to build.' }
}

$repoVolume = "${repoRoot}:/repo:ro"
$sourcesVolume = "$((Resolve-Path $SourceDirectory).Path):/sources:ro"
$ndkVolume = "$((Resolve-Path $NdkArchive).Path):/downloads/ndk.zip:ro"
$outputVolume = "${outputDirectory}:/output"
$scriptArguments = @(
    'run', '--rm', '--platform', 'linux/amd64',
    '-e', 'PROJECT_DIR=/repo',
    '-e', 'MEDIA_SOURCE_DIR=/sources',
    '-e', 'MEDIA_OUTPUT_DIR=/output',
    '-e', 'MEDIA_WORK_DIR=/tmp/animecaos-native',
    '-e', 'ANDROID_NDK_ARCHIVE=/downloads/ndk.zip',
    '-e', "BUILD_CORES=$BuildCores",
    '-v', $repoVolume,
    '-v', $sourcesVolume,
    '-v', $ndkVolume,
    '-v', $outputVolume,
    $imageName,
    '/repo/mobile/native/scripts/build_media.sh'
)
if ($PrepareOnly) { $scriptArguments += '--prepare-only' }

$logPath = Join-Path $outputDirectory ('build-' + (Get-Date -Format 'yyyyMMdd-HHmmss') + '.log')
& docker @scriptArguments 2>&1 | Tee-Object -FilePath $logPath
if ($LASTEXITCODE -ne 0) { throw "Native media container failed with exit code $LASTEXITCODE." }
