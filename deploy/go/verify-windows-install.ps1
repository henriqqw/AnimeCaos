param(
  [Parameter(Mandatory = $true)][string]$Installer,
  [Parameter(Mandatory = $true)][string]$PortableZip,
  [Parameter(Mandatory = $true)][string]$UpdateZip
)

$ErrorActionPreference = "Stop"
$root = Join-Path $env:RUNNER_TEMP "animecaos-installed-e2e"
$installDir = Join-Path $root "installed"
$portableDir = Join-Path $root "portable"
$portableData = Join-Path $root "portable-data"
$installData = Join-Path $root "installed-data"
$setupLog = Join-Path $root "setup.log"
New-Item -ItemType Directory -Force -Path $root, $portableData, $installData | Out-Null
# Exercise the real legacy-import path with disposable data before the first
# launch of the packaged portable app.
'{"Migrated Anime":[[[["https://legacy.invalid/video/12"],"animefire"]],0]}' |
  Set-Content -LiteralPath (Join-Path $portableData "history.json") -Encoding utf8

# Microsoft's documented check for the WebView2 Evergreen Runtime: the pv value
# of the per-machine key (WOW6432Node on 64-bit Windows) or of the per-user key.
function Get-WebView2RuntimeVersion {
  $client = 'Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'
  foreach ($key in @("HKLM:\SOFTWARE\WOW6432Node\$client", "HKCU:\Software\$client")) {
    $version = (Get-ItemProperty -LiteralPath $key -Name pv -ErrorAction SilentlyContinue).pv
    if ($version -and $version -ne '0.0.0.0') { return $version }
  }
  return $null
}

function Get-AppProcesses([string]$fullPath) {
  Get-CimInstance Win32_Process -Filter "Name='AnimeCaos.exe'" |
    Where-Object { $_.ExecutablePath -and $_.ExecutablePath.Equals($fullPath, [StringComparison]::OrdinalIgnoreCase) }
}

# Every WebView2 process of a host carries its executable name on the command
# line; the runner has no other AnimeCaos.
function Get-AppWebViewProcesses {
  Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe'" |
    Where-Object { $_.CommandLine -and $_.CommandLine -match '--webview-exe-name=AnimeCaos\.exe(\s|$)' }
}

# Stops the app. Its WebView2 processes close with the host; the ones still
# alive after a grace period are stopped so the next launch does not meet a
# closing profile. -AppOnly leaves them closing, like a real quit before the
# update helper runs.
function Stop-AppProcesses([string]$path, [switch]$AppOnly) {
  $fullPath = [IO.Path]::GetFullPath($path)
  Get-AppProcesses $fullPath | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }
  $graceEnd = [DateTime]::UtcNow.AddSeconds(5)
  $deadline = [DateTime]::UtcNow.AddSeconds(20)
  do {
    $appStillRunning = Get-AppProcesses $fullPath | Select-Object -First 1
    $webViewStillRunning = if ($AppOnly) { $null } else { Get-AppWebViewProcesses | Select-Object -First 1 }
    if (-not $appStillRunning -and -not $webViewStillRunning) { return }
    if ($appStillRunning) { Stop-Process -Id $appStillRunning.ProcessId -Force -ErrorAction SilentlyContinue }
    if ($webViewStillRunning -and [DateTime]::UtcNow -gt $graceEnd) {
      Stop-Process -Id $webViewStillRunning.ProcessId -Force -ErrorAction SilentlyContinue
    }
    Start-Sleep -Milliseconds 250
  } while ([DateTime]::UtcNow -lt $deadline)

  throw "Os processos do app/WebView2 não encerraram: $fullPath"
}

# The WebView2 browser process is a child of the host. It must come from the
# Evergreen Runtime, outside the package. Without a runtime, Wails stops on its
# installation dialog and no WebView2 process starts.
function Wait-AppWebView([int]$appPid, [string]$appPath) {
  $packagePrefix = [IO.Path]::GetFullPath((Split-Path ([IO.Path]::GetFullPath($appPath)))).TrimEnd('\') + '\'
  $deadline = [DateTime]::UtcNow.AddSeconds(30)
  while ([DateTime]::UtcNow -lt $deadline) {
    $browser = Get-CimInstance Win32_Process -Filter "Name='msedgewebview2.exe' AND ParentProcessId=$appPid" | Select-Object -First 1
    if ($browser) {
      if (-not $browser.ExecutablePath) { throw "Não foi possível ler o caminho do WebView2 do app (PID $($browser.ProcessId))" }
      if ($browser.ExecutablePath.StartsWith($packagePrefix, [StringComparison]::OrdinalIgnoreCase)) {
        throw "O app abriu um WebView2 de dentro do pacote: $($browser.ExecutablePath)"
      }
      return $browser.ExecutablePath
    }
    if (-not (Get-Process -Id $appPid -ErrorAction SilentlyContinue)) { throw "AnimeCaos encerrou antes de abrir o WebView2: $appPath" }
    Start-Sleep -Milliseconds 500
  }
  throw "O app não abriu o WebView2 do sistema em 30 segundos: $appPath"
}

function Start-AppAndWaitForWebView([string]$appPath, [string]$dataDir) {
  $env:ANIMECAOS_DATA_DIR = $dataDir
  $process = Start-Process -FilePath $appPath -PassThru
  $database = Join-Path $dataDir "state.db"
  $deadline = [DateTime]::UtcNow.AddSeconds(35)
  while ([DateTime]::UtcNow -lt $deadline) {
    if (Test-Path -LiteralPath $database) { break }
    if ($process.HasExited) {
      $log = Join-Path $dataDir "startup-error.log"
      $detail = if (Test-Path -LiteralPath $log) { Get-Content -LiteralPath $log -Raw } else { "sem startup-error.log" }
      throw "AnimeCaos encerrou antes de criar o banco de dados. $detail"
    }
    Start-Sleep -Milliseconds 500
  }
  if (-not (Test-Path -LiteralPath $database)) {
    # Uma falha de abertura deixa a caixa de erro aberta, então o processo não termina; o motivo já está no log.
    $log = Join-Path $dataDir "startup-error.log"
    $detail = if (Test-Path -LiteralPath $log) { " $(Get-Content -LiteralPath $log -Raw)" } else { '' }
    throw "AnimeCaos não criou state.db em 35 segundos.$detail"
  }
  $runtime = Wait-AppWebView $process.Id $appPath
  Write-Output "WebView2 do app: $runtime"
}

if (-not (Test-Path -LiteralPath $Installer)) { throw "Instalador ausente: $Installer" }
if (-not (Test-Path -LiteralPath $PortableZip)) { throw "Pacote portátil ausente: $PortableZip" }
if (-not (Test-Path -LiteralPath $UpdateZip)) { throw "Pacote de atualização ausente: $UpdateZip" }

$runtimeBefore = Get-WebView2RuntimeVersion
Write-Output "WebView2 Runtime antes do teste: $(if ($runtimeBefore) { $runtimeBefore } else { 'ausente' })"

# Installer first: on a runner without the runtime it runs the bootstrapper,
# which the portable app below then finds. A bin/webview2 folder stands in for
# an install of v3.1.x or earlier, which carried the Fixed Version runtime.
$staleRuntime = Join-Path $installDir 'bin\webview2'
New-Item -ItemType Directory -Force -Path $staleRuntime | Out-Null
Set-Content -LiteralPath (Join-Path $staleRuntime 'msedgewebview2.exe') -Value 'fixed runtime of an older package' -Encoding ascii
$installArgs = @('/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', "/DIR=$installDir", "/LOG=$setupLog")
$install = Start-Process -FilePath $Installer -ArgumentList $installArgs -PassThru -Wait
if ($install.ExitCode -ne 0) { throw "Instalador retornou código $($install.ExitCode)" }
$installedApp = Join-Path $installDir "AnimeCaos.exe"
if (-not (Test-Path -LiteralPath $installedApp)) { throw "O instalador não criou $installedApp" }
if (Test-Path -LiteralPath $staleRuntime) { throw "O instalador manteve o WebView2 fixo de uma versão antiga em $staleRuntime" }
if (Test-Path -LiteralPath $setupLog) {
  Select-String -LiteralPath $setupLog -Pattern 'WebView2' | ForEach-Object { Write-Output "setup.log: $($_.Line.Trim())" }
}
$runtimeAfter = Get-WebView2RuntimeVersion
if (-not $runtimeAfter) { throw "O WebView2 Runtime continua ausente depois do instalador; o bootstrapper não o instalou" }
if ($runtimeBefore) {
  Write-Output "WebView2 Runtime já presente ($runtimeAfter); o bootstrapper do instalador não precisou rodar."
} else {
  Write-Output "O bootstrapper do instalador instalou o WebView2 Runtime $runtimeAfter."
}

Start-AppAndWaitForWebView $installedApp $installData
# Quit like the app does before the helper runs: the helper must swap the
# folder while the system WebView2 is still closing.
Stop-AppProcesses $installedApp -AppOnly
$databasePath = Join-Path $installData "state.db"
$beforeUpdate = (Get-FileHash -LiteralPath $databasePath -Algorithm SHA256).Hash

$updaterErrorPath = Join-Path $installDir 'updater-error.log'
$startupErrorPath = Join-Path $installData 'startup-error.log'
Remove-Item -LiteralPath $updaterErrorPath, $startupErrorPath -Force -ErrorAction SilentlyContinue
$psi = [Diagnostics.ProcessStartInfo]::new($installedApp)
$psi.UseShellExecute = $false
foreach ($argument in @('--apply-update', $UpdateZip, '--target', $installDir, '--parent', '2147483647')) {
  [void]$psi.ArgumentList.Add($argument)
}
$helper = [Diagnostics.Process]::Start($psi)
if (-not $helper.WaitForExit(120000)) { $helper.Kill(); throw "Updater não concluiu em 120 segundos" }
if ($helper.ExitCode -ne 0) { throw "Helper do updater retornou código $($helper.ExitCode)" }
if (Test-Path -LiteralPath $updaterErrorPath) {
  $detail = Get-Content -LiteralPath $updaterErrorPath -Raw
  throw "O helper do updater falhou: $detail"
}
$markerPath = Join-Path $installDir "THIRD-PARTY-NOTICES.md"
if (-not (Test-Path -LiteralPath $markerPath)) { throw "O updater não instalou os arquivos do pacote novo" }
$deadline = [DateTime]::UtcNow.AddSeconds(60)
$running = $null
while ([DateTime]::UtcNow -lt $deadline) {
  $running = Get-AppProcesses ([IO.Path]::GetFullPath($installedApp)) | Select-Object -First 1
  if ($running) { break }
  if (Test-Path -LiteralPath $updaterErrorPath) {
    $detail = Get-Content -LiteralPath $updaterErrorPath -Raw
    throw "O helper do updater falhou ao reiniciar o aplicativo: $detail"
  }
  if (Test-Path -LiteralPath $startupErrorPath) {
    $detail = Get-Content -LiteralPath $startupErrorPath -Raw
    throw "O aplicativo atualizado falhou ao iniciar: $detail"
  }
  Start-Sleep -Milliseconds 500
}
if (-not $running) {
  $details = @()
  if (Test-Path -LiteralPath $updaterErrorPath) { $details += "updater-error.log: $(Get-Content -LiteralPath $updaterErrorPath -Raw)" }
  if (Test-Path -LiteralPath $startupErrorPath) { $details += "startup-error.log: $(Get-Content -LiteralPath $startupErrorPath -Raw)" }
  $suffix = if ($details.Count) { " $($details -join '; ')" } else { '' }
  throw "O aplicativo atualizado não permaneceu aberto em até 60 segundos.$suffix"
}
$runtime = Wait-AppWebView ([int]$running.ProcessId) $installedApp
Write-Output "WebView2 do app atualizado: $runtime"
Stop-AppProcesses $installedApp
$afterUpdate = (Get-FileHash -LiteralPath $databasePath -Algorithm SHA256).Hash
if ($afterUpdate -ne $beforeUpdate) { throw "O updater alterou ou perdeu o banco de dados do usuário" }
Write-Output "Instalação, atualização do diretório com o WebView2 do sistema fechando, reinício e preservação de state.db passaram."

$uninstaller = Get-ChildItem -LiteralPath $installDir -Filter 'unins*.exe' -File | Select-Object -First 1
if (-not $uninstaller) { throw "O instalador não criou o desinstalador" }
$remove = Start-Process -FilePath $uninstaller.FullName -ArgumentList @('/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART') -PassThru -Wait
if ($remove.ExitCode -ne 0) { throw "Desinstalador retornou código $($remove.ExitCode)" }
if (Test-Path -LiteralPath $installedApp) { throw "O desinstalador deixou o aplicativo instalado" }
if (-not (Test-Path -LiteralPath $databasePath)) { throw "A desinstalação removeu dados do usuário" }
if ((Get-FileHash -LiteralPath $databasePath -Algorithm SHA256).Hash -ne $beforeUpdate) { throw "A desinstalação alterou os dados do usuário" }
if (-not (Get-WebView2RuntimeVersion)) { throw "A desinstalação removeu o WebView2 Runtime, que é do sistema" }
Write-Output "Desinstalação removeu os binários e preservou os dados e o WebView2 Runtime."

New-Item -ItemType Directory -Force -Path $portableDir | Out-Null
Expand-Archive -LiteralPath $PortableZip -DestinationPath $portableDir -Force
$portableApp = Join-Path $portableDir "AnimeCaos.exe"
if (-not (Test-Path -LiteralPath $portableApp)) { throw "O ZIP portátil não contém AnimeCaos.exe" }
$bundledRuntime = Get-ChildItem -LiteralPath $portableDir -Filter 'msedgewebview2.exe' -File -Recurse | Select-Object -First 1
if ($bundledRuntime -or (Test-Path -LiteralPath (Join-Path $portableDir 'bin/webview2'))) { throw 'O ZIP portátil ainda contém um runtime WebView2.' }
Start-AppAndWaitForWebView $portableApp $portableData
Write-Output "Pacote portátil abriu com o WebView2 do sistema e criou dados isolados."
Stop-AppProcesses $portableApp
$portableCLI = Join-Path $portableDir "animecaos-cli.exe"
$historyOutput = & $portableCLI history --data $portableData 2>&1
if ($LASTEXITCODE -ne 0) { throw "CLI empacotado não leu o histórico migrado: $historyOutput" }
$history = ($historyOutput -join "`n") | ConvertFrom-Json
if (-not ($history | Where-Object { $_.anime.title -eq 'Migrated Anime' -and $_.episode.number -eq 12 })) {
  throw "O pacote não importou a posição de histórico legada: $historyOutput"
}
if (-not (Test-Path -LiteralPath (Join-Path $portableData "legacy-backup/history.json"))) {
  throw "A migração não preservou backup do histórico legado"
}
Write-Output "CLI empacotado carregou o episódio legado e preservou o arquivo de origem."
