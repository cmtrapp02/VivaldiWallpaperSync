# Prompts for your Unsplash access key without showing it, and stores it in
# Windows Credential Manager. The key never goes on a command line, into shell
# history, or into any file.
param(
    [string]$Exe = "$env:LOCALAPPDATA\VivaldiWallpaperSync\vivaldi-wallpaper-sync.exe"
)
$ErrorActionPreference = 'Stop'
if (-not (Test-Path $Exe)) {
    $Exe = Join-Path $PSScriptRoot '..\dist\vivaldi-wallpaper-sync.exe'
}
if (-not (Test-Path $Exe)) {
    throw "Can't find vivaldi-wallpaper-sync.exe. Build it or run install first, or pass -Exe <path>."
}

$secure = Read-Host 'Unsplash access key' -AsSecureString
$bstr = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secure)
try {
    $plain = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($bstr)
    # Piping makes PowerShell wait for the windowless exe and show its output.
    $plain | & $Exe set-unsplash-key | Out-Host
} finally {
    [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($bstr)
    Remove-Variable plain -ErrorAction SilentlyContinue
}
