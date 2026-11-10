param([switch]$AllPlatforms)
$ErrorActionPreference='Stop'
$projectRoot=Split-Path $PSScriptRoot -Parent
Push-Location $projectRoot
try {
    & ./scripts/Check-Version.ps1
    . ./scripts/Bootstrap.ps1
    Push-Location web
    try { & npm run build; if ($LASTEXITCODE -ne 0) { throw 'Frontend build failed.' } } finally { Pop-Location }
    New-Item -ItemType Directory -Path releases/current -Force | Out-Null
    & go build -trimpath -o releases/current/devicehub.exe ./cmd/devicehub
    if ($LASTEXITCODE -ne 0) { throw 'Go build failed.' }
    if ($AllPlatforms) {
        $originalOS=$env:GOOS; $originalArch=$env:GOARCH
        try {
            foreach ($target in @(@('linux','amd64'),@('linux','arm64'),@('darwin','arm64'),@('darwin','amd64'),@('windows','arm64'))) {
                $env:GOOS=$target[0]; $env:GOARCH=$target[1]
                $suffix=if ($env:GOOS -eq 'windows') { '.exe' } else { '' }
                & go build -trimpath -o ("releases/current/devicehub-$($target[0])-$($target[1])$suffix") ./cmd/devicehub
                if ($LASTEXITCODE -ne 0) { throw "Cross-build failed for $target" }
            }
        } finally { $env:GOOS=$originalOS; $env:GOARCH=$originalArch }
    }
    Get-ChildItem releases/current -File | Where-Object { $_.Name -ne 'SHA256SUMS.txt' } | ForEach-Object { "{0}  {1}" -f (Get-FileHash -LiteralPath $_.FullName -Algorithm SHA256).Hash.ToLowerInvariant(),$_.Name } | Set-Content releases/current/SHA256SUMS.txt
} finally { Pop-Location }
