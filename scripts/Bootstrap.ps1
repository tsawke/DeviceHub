param()
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
$toolsDirectory = Join-Path $projectRoot 'work/tools'
New-Item -ItemType Directory -Path $toolsDirectory -Force | Out-Null
if (!(Test-Path (Join-Path $projectRoot 'work/go.mod'))) { "module devicehub-local-work`n`ngo 1.26.0" | Set-Content (Join-Path $projectRoot 'work/go.mod') }
$goExecutable = Join-Path $toolsDirectory 'go/bin/go.exe'
if (!(Test-Path $goExecutable)) {
    $release = Get-Content -Raw (Join-Path $projectRoot 'scripts/toolchain.json') | ConvertFrom-Json
    $archive = $release
    if (!$archive) { throw 'No official Windows amd64 Go archive found.' }
    $archivePath = Join-Path $toolsDirectory $archive.filename
    Write-Host "Downloading $($archive.filename) into project tools..."
    Invoke-WebRequest -Uri ('https://go.dev/dl/' + $archive.filename) -OutFile $archivePath
    if ((Get-FileHash -LiteralPath $archivePath -Algorithm SHA256).Hash.ToLowerInvariant() -ne $archive.sha256) { throw 'Go archive SHA-256 mismatch.' }
    Expand-Archive -LiteralPath $archivePath -DestinationPath $toolsDirectory -Force
    [pscustomobject]@{ version=$release.version; filename=$archive.filename; sha256=$archive.sha256 } | ConvertTo-Json | Set-Content (Join-Path $toolsDirectory 'go-toolchain.json')
}
$env:PATH = (Split-Path $goExecutable -Parent) + [IO.Path]::PathSeparator + $env:PATH
$env:GOPATH = Join-Path $projectRoot 'work/gopath'
$env:GOCACHE = Join-Path $projectRoot 'work/gocache'
& $goExecutable version
