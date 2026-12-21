# Downloads the official GoodbyeDPI release and copies the x86_64 files into payload\.
# The files are verified against pinned SHA-256 hashes; the script stops if they differ.
# Offline: $env:GOODBYEDPI_ZIP = 'C:\path\goodbyedpi-0.2.3rc3-2.zip'; .\scripts\fetch-goodbyedpi.ps1
$ErrorActionPreference = 'Stop'

$Version = '0.2.3rc3'
$Zip     = 'goodbyedpi-0.2.3rc3-2.zip'
$Url     = "https://github.com/ValdikSS/GoodbyeDPI/releases/download/$Version/$Zip"
$Sha256  = @{
  'goodbyedpi.exe'  = '8d412b094bb9c137ff25ba9a794d1122ecc84bb776debff6c249723a13cc31cd'
  'WinDivert.dll'   = '6110bfa44667405179c3e15e12af1b62037e447ed59b054b19042032995e6c7e'
  'WinDivert64.sys' = 'e69b5ba3f0cd6cfb2983e442636e7f0b342b61b15264b0328317d4559c82cf50'
}

$Root = Split-Path -Parent $PSScriptRoot
$Dest = Join-Path $Root 'payload'
$Tmp  = Join-Path ([IO.Path]::GetTempPath()) ([Guid]::NewGuid())
New-Item -ItemType Directory -Path $Tmp | Out-Null
try {
  if ($env:GOODBYEDPI_ZIP) {
    Write-Host "Using local archive $env:GOODBYEDPI_ZIP"
    Copy-Item $env:GOODBYEDPI_ZIP (Join-Path $Tmp $Zip)
  } else {
    Write-Host "Downloading $Url"
    Invoke-WebRequest -Uri $Url -OutFile (Join-Path $Tmp $Zip) -UseBasicParsing
  }
  Expand-Archive -Path (Join-Path $Tmp $Zip) -DestinationPath (Join-Path $Tmp 'x')
  $fail = $false
  foreach ($f in $Sha256.Keys) {
    $src = Get-ChildItem -Path (Join-Path $Tmp 'x') -Recurse -File -Filter $f |
           Where-Object { $_.DirectoryName -like '*x86_64' } | Select-Object -First 1
    if (-not $src) { Write-Host "ERROR: $f not found in $Zip"; $fail = $true; continue }
    $got = (Get-FileHash -Algorithm SHA256 $src.FullName).Hash.ToLower()
    if ($got -ne $Sha256[$f]) {
      Write-Host "ERROR: SHA-256 mismatch for $f`n  expected $($Sha256[$f])`n  got      $got"
      $fail = $true; continue
    }
    Copy-Item $src.FullName (Join-Path $Dest $f) -Force
    Write-Host "OK  $f"
  }
  if ($fail) { exit 1 }
} finally {
  Remove-Item -Recurse -Force $Tmp
}
