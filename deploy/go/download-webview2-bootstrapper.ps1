param(
  [string]$Destination = 'bin'
)

# Downloads the WebView2 Evergreen Bootstrapper that the Windows installer
# carries. Setup runs it with /silent /install only when the WebView2 Runtime
# is missing (deploy/go/windows.iss); the app and the portable ZIP do not ship
# it. Microsoft replaces the file behind the permanent link, so there is no
# hash to pin: the checks are the Microsoft Authenticode signature and the
# product name, and the version and SHA-256 go to the log.

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$root = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
$destinationPath = [IO.Path]::GetFullPath((Join-Path $root $Destination))
$binRoot = [IO.Path]::GetFullPath((Join-Path $root 'bin'))
$binPrefix = $binRoot.TrimEnd([IO.Path]::DirectorySeparatorChar) + [IO.Path]::DirectorySeparatorChar
if ($destinationPath -ne $binRoot -and -not $destinationPath.StartsWith($binPrefix, [StringComparison]::OrdinalIgnoreCase)) {
  throw 'O destino do bootstrapper do WebView2 precisa permanecer dentro de bin/.'
}

# The "Evergreen Bootstrapper" link of the WebView2 download page, the same one
# the Wails "download" strategy uses when the app opens without the runtime.
$url = 'https://go.microsoft.com/fwlink/p/?LinkId=2124703'
$name = 'MicrosoftEdgeWebview2Setup.exe'
$tempRoot = if ([string]::IsNullOrWhiteSpace($env:RUNNER_TEMP)) { [IO.Path]::GetTempPath() } else { $env:RUNNER_TEMP }
$work = Join-Path $tempRoot "animecaos-webview2-bootstrapper-$PID"
$download = Join-Path $work $name
$target = Join-Path $destinationPath $name
New-Item -ItemType Directory -Force $work, $destinationPath | Out-Null

try {
  for ($attempt = 1; $attempt -le 3; $attempt++) {
    try {
      Invoke-WebRequest -Uri $url -OutFile $download
      break
    } catch {
      if ($attempt -eq 3) { throw }
      Write-Warning "Download do bootstrapper do WebView2 falhou (tentativa $attempt/3): $($_.Exception.Message)"
      Start-Sleep -Seconds (10 * $attempt)
    }
  }

  $signature = Get-AuthenticodeSignature -LiteralPath $download
  if ($signature.Status -ne 'Valid' -or $signature.SignerCertificate.Subject -notmatch '^CN=Microsoft Corporation,') {
    throw "A assinatura Microsoft do bootstrapper do WebView2 não foi validada: $($signature.Status) $($signature.SignerCertificate.Subject)"
  }
  $info = (Get-Item -LiteralPath $download).VersionInfo
  if ($info.ProductName -notmatch '^Microsoft Edge') {
    throw "O arquivo baixado não é o bootstrapper do WebView2: produto '$($info.ProductName)'."
  }

  Copy-Item -LiteralPath $download -Destination $target -Force
  $hash = (Get-FileHash -LiteralPath $target -Algorithm SHA256).Hash.ToLowerInvariant()
  Write-Output "Bootstrapper do WebView2 Evergreen: $($info.ProductName) $($info.FileVersion), $((Get-Item -LiteralPath $target).Length) bytes"
  Write-Output "SHA-256: $hash"
  Write-Output "Origem oficial: $url"
  Write-Output "Assinatura: $($signature.SignerCertificate.Subject)"
  if ($env:GITHUB_STEP_SUMMARY) {
    Add-Content -Path $env:GITHUB_STEP_SUMMARY -Value "Bootstrapper do WebView2 no instalador: $($info.FileVersion), SHA-256 ``$hash``."
  }
} finally {
  if (Test-Path -LiteralPath $work) { Remove-Item -LiteralPath $work -Recurse -Force -ErrorAction SilentlyContinue }
}
