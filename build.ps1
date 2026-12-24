# Builds BetterGoodbyeDPI.exe on Windows and packs the release zip in dist\. Requires Go (https://go.dev/dl/).
#   .\build.ps1 -Version v1.0.1
param([string]$Version = 'dev')
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
function Check { if ($LASTEXITCODE -ne 0) { throw "The last command failed (exit code $LASTEXITCODE)" } }
$num = $Version.TrimStart('v'); if ($num -notmatch '^\d+(\.\d+)*$') { $num = '0.0.0' }
if (-not (Test-Path 'payload\goodbyedpi.exe')) { & .\scripts\fetch-goodbyedpi.ps1 }
go test ./internal/...; Check
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 --product-version $num --file-version $num; Check
$env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go build -trimpath -ldflags "-H windowsgui -X main.appVersion=$Version" -o BetterGoodbyeDPI.exe .; Check

$dir = 'dist\BetterGoodbyeDPI'
if (Test-Path dist) { Remove-Item -Recurse -Force dist }
New-Item -ItemType Directory -Path "$dir\goodbyedpi" | Out-Null
Copy-Item BetterGoodbyeDPI.exe, LICENSE, THIRD_PARTY_NOTICES.md $dir
Copy-Item payload\goodbyedpi.exe, payload\WinDivert.dll, payload\WinDivert64.sys "$dir\goodbyedpi"
Copy-Item -Recurse payload\licenses "$dir\licenses"
# Microsoft's signed loader: with this file on disk, go-webview2 does not unpack its own copy in memory.
$wv = go list -m -f '{{.Dir}}' github.com/jchv/go-webview2; Check
Copy-Item "$wv\webviewloader\sdk\x64\WebView2Loader.dll" $dir
Compress-Archive -Path $dir -DestinationPath "dist\BetterGoodbyeDPI-$Version.zip" -Force
Write-Host "Built dist\BetterGoodbyeDPI-$Version.zip"
