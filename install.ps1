$ErrorActionPreference = "Stop"

$Repo = "elqxxz/GoVert"
$InstallDir = "$env:LOCALAPPDATA\Programs\GoVert"
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

Write-Host "Fetching latest release info..." -ForegroundColor Cyan
$ApiUrl = "https://github.com" + "/repos/$Repo/releases/latest"
$Release = Invoke-RestMethod -Uri $ApiUrl
$Asset = $Release.assets | Where-Object { $_.name -like "*.exe" } | Select-Object -First 1

if (-not $Asset) {
    throw "В последнем релизе не найден .exe файл"
}

$ExePath = "$InstallDir\GoVert.exe"
Write-Host "Downloading $($Asset.name)..." -ForegroundColor Cyan
Invoke-WebRequest -Uri $Asset.browser_download_url -OutFile $ExePath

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
