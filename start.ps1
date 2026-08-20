# ==============================================================================
# poc-hire: Universal 1-Click Startup Script for Windows (PowerShell)
# ==============================================================================

$Port = 8080
$Url = "http://localhost:$Port"

Write-Host ""
Write-Host "==========================================================================" -ForegroundColor Cyan
Write-Host "          🚀 poc-hire: AI-Powered Job Crawler & Recruiter Dashboard       " -ForegroundColor Yellow
Write-Host "==========================================================================" -ForegroundColor Cyan
Write-Host ""

# 1. Check Go
Write-Host "🔍 Step 1/5: Checking Go installation..." -ForegroundColor White
$GoCmd = Get-Command go -ErrorAction SilentlyContinue
if (-not $GoCmd) {
    Write-Host "❌ Error: Go is not installed on this system." -ForegroundColor Red
    Write-Host "👉 Please install Go from: https://go.dev/dl/" -ForegroundColor Yellow
    Exit 1
}
$GoVersion = & go version
Write-Host "   ✅ Found Go: $GoVersion" -ForegroundColor Green

# 2. Check .env
Write-Host ""
Write-Host "🔍 Step 2/5: Checking environment configuration..." -ForegroundColor White
if (-not (Test-Path ".env")) {
    if (Test-Path ".env.example") {
        Write-Host "   ⚠️  No .env file found. Creating .env from .env.example..." -ForegroundColor Yellow
        Copy-Item ".env.example" ".env"
        Write-Host "   ✅ Created .env! (Don't forget to set your GEMINI_API_KEY in .env)" -ForegroundColor Green
    }
} else {
    Write-Host "   ✅ .env file detected." -ForegroundColor Green
}

# 3. Check Go dependencies
Write-Host ""
Write-Host "🔍 Step 3/5: Verifying Go module dependencies..." -ForegroundColor White
& go mod download
Write-Host "   ✅ Dependencies verified." -ForegroundColor Green

# 4. Check if port is in use
Write-Host ""
Write-Host "🔍 Step 4/5: Checking if server is already running on port $Port..." -ForegroundColor White
$PortActive = Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue
if ($PortActive) {
    Write-Host "   ⚡ Server already running on port $Port!" -ForegroundColor Yellow
    Write-Host "   🌐 Opening browser at $Url..." -ForegroundColor Cyan
    Start-Process $Url
    Exit 0
}

# 5. Build binary
Write-Host ""
Write-Host "🔨 Step 5/5: Building poc-hire binary..." -ForegroundColor White
if (-not (Test-Path "bin")) { New-Item -ItemType Directory -Path "bin" | Out-Null }
& go build -o bin/poc-hire.exe ./cmd/poc-hire
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Build failed!" -ForegroundColor Red
    Exit 1
}
Write-Host "   ✅ Build successful: bin/poc-hire.exe" -ForegroundColor Green

# 6. Open Browser and Launch
Write-Host ""
Write-Host "🚀 Launching Web Dashboard on $Url..." -ForegroundColor Cyan
Start-Job -ScriptBlock { param($u) Start-Sleep -Seconds 2; Start-Process $u } -ArgumentList $Url | Out-Null

& bin/poc-hire.exe --ui --port $Port
