# Runs the Go API and the Next.js dashboard together; Ctrl+C stops both.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$serverExe = Join-Path $env:TEMP 'phishscan-dev-server.exe'
$server = $null
$web = $null

Push-Location $root
try {
  Write-Host 'Membangun server Go...'
  go build -o $serverExe ./cmd/server
  $server = Start-Process -FilePath $serverExe -ArgumentList '--data-dir', 'data' -NoNewWindow -PassThru
  $web = Start-Process -FilePath 'npm.cmd' -ArgumentList 'run', 'dev' `
    -WorkingDirectory (Join-Path $root 'web') -NoNewWindow -PassThru
  Write-Host 'API  http://127.0.0.1:8080'
  Write-Host 'Web  http://localhost:3000'
  Write-Host 'Tekan Ctrl+C untuk menghentikan keduanya.'
  Wait-Process -Id $web.Id
}
finally {
  foreach ($proc in @($web, $server)) {
    if ($proc -and -not $proc.HasExited) {
      taskkill /PID $proc.Id /T /F 2>$null | Out-Null
    }
  }
  Pop-Location
}
