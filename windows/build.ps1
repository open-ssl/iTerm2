# Native Windows build (PowerShell): .\build.ps1   -> dist-windows\iTerm2.exe (+ iTerm2-Setup.exe if makensis is on PATH, else a zip)
# Needs: Go 1.26+, Node.js + pnpm (npm i -g pnpm). Optional: NSIS (winget install NSIS.NSIS) for the installer.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$Version = if ($env:VERSION) { $env:VERSION } else { '0.1.0' }
foreach ($t in 'go', 'node', 'pnpm') { if (-not (Get-Command $t -ErrorAction SilentlyContinue)) { throw "$t is not installed or not on PATH" } }

Push-Location frontend
pnpm install; if ($LASTEXITCODE) { throw 'pnpm install failed' }
pnpm build;   if ($LASTEXITCODE) { throw 'pnpm build failed' }
Pop-Location

$Out = 'dist-windows'
if (Test-Path $Out) { Remove-Item -Recurse -Force $Out }
New-Item -ItemType Directory $Out | Out-Null

$env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go build -tags production -trimpath -ldflags='-w -s -H windowsgui' -o "$Out\iTerm2.exe" .
if ($LASTEXITCODE) { throw 'go build failed' }
Copy-Item build\windows\icon.ico "$Out\icon.ico"

$nsis = Get-Command makensis -ErrorAction SilentlyContinue
if (-not $nsis) { $p = "${env:ProgramFiles(x86)}\NSIS\makensis.exe"; if (Test-Path $p) { $nsis = $p } }
if ($nsis) {
  & $nsis /V2 "/DVERSION=$Version" "/DSRCDIR=$PWD\$Out" "/DOUTFILE=$PWD\$Out\iTerm2-Setup.exe" build\windows\installer.nsi
  if ($LASTEXITCODE) { throw 'makensis failed' }
  Write-Host "Installer: $Out\iTerm2-Setup.exe"
} else {
  Compress-Archive -Path "$Out\iTerm2.exe" -DestinationPath "$Out\iTerm2-windows-x64.zip" -Force
  Write-Host "NSIS not found: made $Out\iTerm2-windows-x64.zip (run $Out\iTerm2.exe directly)"
}
