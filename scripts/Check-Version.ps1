param()
$ErrorActionPreference='Stop'
$projectRoot=Split-Path $PSScriptRoot -Parent
$version=(Get-Content (Join-Path $projectRoot 'VERSION')).Trim()
$webVersion=(Get-Content -Raw (Join-Path $projectRoot 'web/package.json') | ConvertFrom-Json).version
$backend=Get-Content -Raw (Join-Path $projectRoot 'internal/hub/engine.go')
$match=[regex]::Match($backend,'const Version = "([^"]+)"')
if (!$match.Success -or $match.Groups[1].Value -ne $version -or $webVersion -ne $version) { throw 'VERSION, web/package.json and internal/hub/engine.go must agree.' }
Write-Host "Version consistency: $version"
