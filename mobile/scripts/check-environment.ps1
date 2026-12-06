$ErrorActionPreference = "Stop"
$sdk = if ($env:ANDROID_SDK_ROOT) { $env:ANDROID_SDK_ROOT } elseif ($env:ANDROID_HOME) { $env:ANDROID_HOME } else { Join-Path $env:LOCALAPPDATA "Android\Sdk" }
$jdk = if ($env:ANIMECAOS_JDK21) { $env:ANIMECAOS_JDK21 } else { "C:\Program Files\Eclipse Adoptium\jdk-21.0.12.8-hotspot" }

$required = @{
    "Go 1.26+" = { (Get-Command go -ErrorAction Stop).Source }
    "Node 22+" = { (Get-Command node -ErrorAction Stop).Source }
    "JDK 21" = { if (-not (Test-Path "$jdk\bin\javac.exe")) { throw "JDK 21 não encontrado em $jdk" }; "$jdk\bin\javac.exe" }
    "Android SDK API 36" = { if (-not (Test-Path "$sdk\platforms\android-36\android.jar")) { throw "SDK API 36 não encontrado em $sdk" }; "$sdk\platforms\android-36" }
    "Build Tools 36.1.0" = { if (-not (Test-Path "$sdk\build-tools\36.1.0\aapt2.exe")) { throw "Build Tools 36.1.0 ausentes" }; "$sdk\build-tools\36.1.0" }
    "NDK r29" = { if (-not (Test-Path "$sdk\ndk\29.0.14206865\toolchains\llvm\prebuilt\windows-x86_64\bin\clang.exe")) { throw "NDK r29 fixado ausente" }; "$sdk\ndk\29.0.14206865" }
}

$failed = $false
foreach ($name in $required.Keys) {
    try { Write-Output ("OK {0}: {1}" -f $name, (& $required[$name])) }
    catch { $failed = $true; Write-Error ("FALTA {0}: {1}" -f $name, $_.Exception.Message) }
}
if ($failed) { exit 1 }
Write-Output "Ambiente básico Android pronto; isso não valida compilação nem execução do aplicativo."
