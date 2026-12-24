$ErrorActionPreference = "Stop"

$Repo = "elqxxz/GoVert"
$InstallDir = "$env:LOCALAPPDATA\Programs\GoVert"
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

$DownloadUrl = "https://github.com/$Repo/releases/latest/download/GoVert.exe"
$ExePath = "$InstallDir\GoVert.exe"

Write-Host "Downloading latest release..." -ForegroundColor Cyan
Invoke-WebRequest -Uri $DownloadUrl -OutFile $ExePath

$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($UserPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$InstallDir", "User")
}

if (-not (Get-Command "ffmpeg" -ErrorAction SilentlyContinue)) {
    Write-Host "Installing FFmpeg..." -ForegroundColor Yellow
    winget install --id Gyan.FFmpeg -e --source winget --accept-package-agreements --accept-source-agreements
}

if (-not (Get-Command "pandoc" -ErrorAction SilentlyContinue)) {
    Write-Host "Installing Pandoc..." -ForegroundColor Yellow
    winget install --id JohnMacFarlane.Pandoc -e --source winget --accept-package-agreements --accept-source-agreements
}

Write-Host "`nInstalled to $ExePath. Restart terminal and run 'GoVert'." -ForegroundColor Green
