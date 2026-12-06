$ErrorActionPreference = "Stop"
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$jdk = if ($env:ANIMECAOS_JDK21) { $env:ANIMECAOS_JDK21 } else { "C:\Program Files\Eclipse Adoptium\jdk-21.0.12.8-hotspot" }
& (Join-Path $PSScriptRoot "check-environment.ps1")
if (-not $?) { exit 1 }
$env:JAVA_HOME = $jdk
$env:Path = "$jdk\bin;$env:Path"
$frontendDir = Join-Path $repoRoot "mobile\frontend"
Push-Location $frontendDir
try {
    npm ci
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    npm test -- --run
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally { Pop-Location }
& (Join-Path $PSScriptRoot "build-aar.ps1")
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location (Join-Path $repoRoot "mobile\android")
try {
    & .\gradlew.bat testDebugUnitTest lintDebug assembleDebug --no-daemon
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    $apk = Join-Path $repoRoot "mobile\android\app\build\outputs\apk\debug\app-debug.apk"
    $artifactDir = Join-Path $repoRoot "mobile\artifacts"
    New-Item -ItemType Directory -Path $artifactDir -Force | Out-Null
    Copy-Item -LiteralPath $apk -Destination (Join-Path $artifactDir "AnimeCaos-debug.apk") -Force
    Get-FileHash -Algorithm SHA256 (Join-Path $artifactDir "AnimeCaos-debug.apk")
} finally { Pop-Location }
