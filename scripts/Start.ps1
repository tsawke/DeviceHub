param([string]$Listen='127.0.0.1:8787',[switch]$ShowToken,[switch]$Build)
$ErrorActionPreference='Stop'
$projectRoot=Split-Path $PSScriptRoot -Parent
$exe=Join-Path $projectRoot 'releases/current/devicehub.exe'
if ($Build -or !(Test-Path $exe)) { & (Join-Path $PSScriptRoot 'Build.ps1'); if ($LASTEXITCODE -ne 0) { throw 'Build failed.' } }
$tokenFile=Join-Path $projectRoot 'data/hub/admin.token'
if ($ShowToken -and (Test-Path $tokenFile)) { Write-Host 'Local access token:'; Get-Content -LiteralPath $tokenFile }
Push-Location $projectRoot
try { & $exe serve --listen $Listen --data data/hub } finally { Pop-Location }
