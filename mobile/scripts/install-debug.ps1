param([string]$ApkPath = (Join-Path (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path "mobile\artifacts\AnimeCaos-debug.apk"))

$ErrorActionPreference = "Stop"
if (-not (Test-Path -LiteralPath $ApkPath)) { throw "APK de desenvolvimento não encontrado: $ApkPath" }
$adb = if ($env:ANDROID_SDK_ROOT) { Join-Path $env:ANDROID_SDK_ROOT "platform-tools\adb.exe" } else { (Get-Command adb -ErrorAction Stop).Source }
$devices = @(& $adb devices | Select-String "`tdevice$")
if ($devices.Count -ne 1) { throw "Esperava exatamente um aparelho/emulador autorizado online; encontrados: $($devices.Count). Nenhum dispositivo foi alterado." }
& $adb install -r $ApkPath
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& $adb shell am start -n com.animecaos.mobile.debug/com.animecaos.mobile.MainActivity
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
