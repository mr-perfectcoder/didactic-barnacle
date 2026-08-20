@echo off
setlocal enabledelayedexpansion

REM ==============================================================================
REM poc-hire: Universal 1-Click Startup Script for Windows (Batch)
REM ==============================================================================

set PORT=8080
set URL=http://localhost:%PORT%

echo.
echo ==========================================================================
echo           🚀 poc-hire: AI-Powered Job Crawler ^& Recruiter Dashboard       
echo ==========================================================================
echo.

REM 1. Check if Go is installed
echo 🔍 Step 1/5: Checking Go installation...
where go >nul 2>nul
if %errorlevel% neq 0 (
    echo ❌ Error: Go is not installed on this system.
    echo 👉 Please install Go from: https://go.dev/dl/
    pause
    exit /b 1
)
for /f "tokens=*" %%g in ('go version') do set GO_VERSION=%%g
echo    ✅ Found Go: %GO_VERSION%

REM 2. Check for .env file
echo.
echo 🔍 Step 2/5: Checking environment configuration...
if not exist ".env" (
    if exist ".env.example" (
        echo    ⚠️  No .env file found. Creating .env from .env.example...
        copy .env.example .env >nul
        echo    ✅ Created .env! ^(Set your GEMINI_API_KEY in .env^)
    )
) else (
    echo    ✅ .env file detected.
)

REM 3. Check Go dependencies
echo.
echo 🔍 Step 3/5: Verifying Go module dependencies...
go mod download
echo    ✅ Dependencies verified.

REM 4. Check if server is already running on port
echo.
echo 🔍 Step 4/5: Checking if server is already running on port %PORT%...
netstat -ano | findstr /R /C:":%PORT% .*LISTENING" >nul 2>nul
if %errorlevel% equ 0 (
    echo    ⚡ A service is already running on port %PORT%!
    echo    🌐 Opening browser at %URL%...
    start %URL%
    echo.
    echo ✅ Dashboard is active at %URL%.
    pause
    exit /b 0
)

REM 5. Build the binary
echo.
echo 🔨 Step 5/5: Building poc-hire binary...
if not exist "bin" mkdir bin
go build -o bin\poc-hire.exe ./cmd/poc-hire
if %errorlevel% neq 0 (
    echo ❌ Build failed!
    pause
    exit /b 1
)
echo    ✅ Build successful: bin\poc-hire.exe

REM 6. Open browser & launch server
echo.
echo 🚀 Launching Web Dashboard on %URL%...
start timeout /t 2 /nobreak >nul & start %URL%

bin\poc-hire.exe --ui --port %PORT%
