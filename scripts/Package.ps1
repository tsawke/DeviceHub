param()
$ErrorActionPreference='Stop'
$projectRoot=Split-Path $PSScriptRoot -Parent
& (Join-Path $PSScriptRoot 'Check-Version.ps1')
$version=(Get-Content (Join-Path $projectRoot 'VERSION')).Trim()
$releaseRoot=Join-Path $projectRoot "releases/v$version"
if (Test-Path $releaseRoot) { throw "Release directory already exists: $releaseRoot. Preserve prior releases and increment VERSION for a new iteration." }
New-Item -ItemType Directory -Path $releaseRoot -Force | Out-Null
$targets=@(
    @{source='devicehub.exe';name='windows-amd64';output='devicehub.exe'},
    @{source='devicehub-windows-arm64.exe';name='windows-arm64';output='devicehub.exe'},
    @{source='devicehub-linux-amd64';name='linux-amd64';output='devicehub'},
    @{source='devicehub-linux-arm64';name='linux-arm64';output='devicehub'},
    @{source='devicehub-darwin-amd64';name='macos-amd64';output='devicehub'},
    @{source='devicehub-darwin-arm64';name='macos-arm64';output='devicehub'}
)
foreach ($target in $targets) {
    $source=Join-Path $projectRoot ('releases/current/'+$target.source)
    if (!(Test-Path $source)) { throw "Missing build: $source" }
    $staging=Join-Path $projectRoot ('work/package/'+$version+'/'+$target.name)
    New-Item -ItemType Directory -Path $staging -Force | Out-Null
    Copy-Item -LiteralPath $source -Destination (Join-Path $staging $target.output)
    Copy-Item -LiteralPath (Join-Path $projectRoot 'LICENSE') -Destination (Join-Path $staging 'LICENSE') -Force
    @"
DeviceHub $version — $($target.name)

Hub: ./$($target.output) serve
Open http://127.0.0.1:8787 and read data/hub/admin.token on the Hub host.
Worker: set DEVICEHUB_ENROLLMENT_TOKEN, then run:
./$($target.output) worker --hub https://YOUR-HUB --name YOUR-DEVICE

macOS/Linux: chmod +x ./$($target.output) before running. Binaries are unsigned.
Only the Windows amd64 runtime was tested for this release; other targets were cross-compiled.
Use trusted personal devices. Remote access needs HTTPS or an explicitly trusted network.
Native iPad execution and automatic architecture adaptation are future work.
"@ | Set-Content (Join-Path $staging 'README.txt') -Encoding utf8
    Compress-Archive -Path (Join-Path $staging '*') -DestinationPath (Join-Path $releaseRoot "DeviceHub-$version-$($target.name).zip")
}
Get-ChildItem -LiteralPath $releaseRoot -File | ForEach-Object { "{0}  {1}" -f (Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256).Hash.ToLowerInvariant(),$_.Name } | Set-Content (Join-Path $releaseRoot 'SHA256SUMS.txt')
Write-Host "Packaged release $version at $releaseRoot"
