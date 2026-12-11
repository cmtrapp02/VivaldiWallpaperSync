# Builds the Windows exe into dist\. It never opens a console window.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
go test ./...
go build -ldflags "-H=windowsgui -s -w" -o dist\vivaldi-wallpaper-sync.exe ./cmd/vivaldi-wallpaper-sync
Write-Host "Built dist\vivaldi-wallpaper-sync.exe"
