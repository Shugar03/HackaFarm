$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Push-Location $root
try {
  pnpm --dir web install
  pnpm --dir web build
  go build -o bin/hackafarm.exe ./cmd/hackafarm
  $localBin = Join-Path $env:USERPROFILE '.local\bin'
  if (Test-Path $localBin) {
    Copy-Item -Force bin/hackafarm.exe (Join-Path $localBin 'hackafarm.exe')
    Write-Host "INSTALLED $(Join-Path $localBin 'hackafarm.exe')"
  }
  Write-Host 'BUILD_COMPLETE bin/hackafarm.exe'
} finally {
  Pop-Location
}
