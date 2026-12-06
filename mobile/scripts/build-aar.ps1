param(
    [string]$Target = "android/arm64,android/amd64"
)

$ErrorActionPreference = "Stop"
$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path
$coreDir = Join-Path $repoRoot "mobile\core"
$sdkRoot = if ($env:ANDROID_SDK_ROOT) { $env:ANDROID_SDK_ROOT } elseif ($env:ANDROID_HOME) { $env:ANDROID_HOME } else { Join-Path $env:LOCALAPPDATA "Android\Sdk" }
$ndkRoot = Join-Path $sdkRoot "ndk\29.0.14206865"
$jdk21 = "C:\Program Files\Eclipse Adoptium\jdk-21.0.12.8-hotspot"

if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw "Go não encontrado no PATH." }
if (-not (Test-Path (Join-Path $sdkRoot "platforms\android-36\android.jar"))) { throw "Android SDK API 36 ausente em $sdkRoot." }
if (-not (Test-Path $ndkRoot)) { throw "NDK r29 fixado ausente: $ndkRoot." }
if (-not (Test-Path (Join-Path $jdk21 "bin\javac.exe"))) { throw "JDK 21 fixado não encontrado em $jdk21." }

$env:ANDROID_HOME = $sdkRoot
$env:ANDROID_SDK_ROOT = $sdkRoot
$env:ANDROID_NDK_HOME = $ndkRoot
$env:ANDROID_NDK_ROOT = $ndkRoot
$env:JAVA_HOME = $jdk21
$env:Path = "$jdk21\bin;$env:Path"

$version = "v0.0.0-20261011034528-197770444867"
Push-Location $coreDir
try {
    go install "golang.org/x/mobile/cmd/gomobile@$version"
    if ($LASTEXITCODE -ne 0) { throw "go install gomobile falhou (exit $LASTEXITCODE)." }
    $gomobile = Join-Path (go env GOPATH) "bin\gomobile.exe"
    & $gomobile init
    if ($LASTEXITCODE -ne 0) { throw "gomobile init falhou (exit $LASTEXITCODE)." }
    $aar = Join-Path $repoRoot "mobile\android\app\libs\animecaos.aar"
    New-Item -ItemType Directory -Path (Split-Path $aar) -Force | Out-Null
    & $gomobile bind -target $Target -androidapi 26 -javapkg com.animecaos.mobile.bindings -o $aar .
    if ($LASTEXITCODE -ne 0) { throw "gomobile bind falhou (exit $LASTEXITCODE)." }
    Write-Output "AAR criado: $aar"
} finally {
    Pop-Location
}
