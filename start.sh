#!/usr/bin/env bash

set -e

# ==============================================================================
# poc-hire: Universal 1-Click Startup Script for macOS & Linux
# ==============================================================================

PORT=8080
URL="http://localhost:${PORT}"

echo ""
echo "=========================================================================="
echo "          🚀 poc-hire: AI-Powered Job Crawler & Recruiter Dashboard       "
echo "=========================================================================="
echo ""

# 1. Check if Go is installed
echo "🔍 Step 1/5: Checking Go installation..."
if ! command -v go &> /dev/null; then
    echo "❌ Error: Go is not installed on this system."
    echo "👉 Please install Go (version 1.20+) from: https://go.dev/dl/"
    exit 1
fi
GO_VERSION=$(go version)
echo "   ✅ Found Go: ${GO_VERSION}"

# 2. Check for .env file
echo ""
echo "🔍 Step 2/5: Checking environment configuration..."
if [ ! -f ".env" ]; then
    if [ -f ".env.example" ]; then
        echo "   ⚠️  No .env file found. Creating .env from .env.example..."
        cp .env.example .env
        echo "   ✅ Created .env! (Don't forget to set your GEMINI_API_KEY / OPENAI_API_KEY in .env)"
    else
        echo "   ℹ️  No .env or .env.example found. Continuing..."
    fi
else
    echo "   ✅ .env file detected."
fi

# 3. Check Go dependencies
echo ""
echo "🔍 Step 3/5: Verifying Go module dependencies..."
go mod download
echo "   ✅ Dependencies verified."

# 4. Check if server is already running on port
echo ""
echo "🔍 Step 4/5: Checking if server is already running on port ${PORT}..."
if lsof -Pi :${PORT} -sTCP:LISTEN -t >/dev/null 2>&1 || nc -z localhost ${PORT} >/dev/null 2>&1; then
    echo "   ⚡ A service is already running on port ${PORT}!"
    echo "   🌐 Opening browser at ${URL}..."
    if command -v open >/dev/null 2>&1; then
        open "${URL}"
    elif command -v xdg-open >/dev/null 2>&1; then
        xdg-open "${URL}"
    fi
    echo ""
    echo "✅ Dashboard is active at ${URL}. To restart, stop the existing process first."
    exit 0
fi

# 5. Build the binary
echo ""
echo "🔨 Step 5/5: Building poc-hire binary..."
mkdir -p bin
go build -o bin/poc-hire ./cmd/poc-hire
echo "   ✅ Build successful: bin/poc-hire"

# 6. Open browser in background after 1 second
echo ""
echo "🚀 Launching Web Dashboard on ${URL}..."
(
    sleep 1.5
    if command -v open >/dev/null 2>&1; then
        open "${URL}"
    elif command -v xdg-open >/dev/null 2>&1; then
        xdg-open "${URL}"
    fi
) &

# 7. Start server (blocks until Ctrl+C)
./bin/poc-hire --ui --port ${PORT}
