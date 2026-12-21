# Builds BetterGoodbyeDPI.exe on Windows. Requires Go (https://go.dev/dl/).
#   .\build.ps1 -Version v1.0.0
param([string]$Version = 'dev')
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$num = $Version.TrimStart('v'); if ($num -notmatch '^\d+(\.\d+)*$') { $num = '0.0.0' }
if (-not (Test-Path 'payload\goodbyedpi.exe')) { & .\scripts\fetch-goodbyedpi.ps1 }
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 --product-version $num --file-version $num
$env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go build -trimpath -ldflags "-H windowsgui -s -w -X main.appVersion=$Version" -o BetterGoodbyeDPI.exe .
Write-Host "Built BetterGoodbyeDPI.exe ($Version)"
