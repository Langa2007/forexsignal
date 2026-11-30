#!/usr/bin/env bash

set -Eeuo pipefail

# Project root
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "$ROOT_DIR"

# Process IDs
API_PID=""
WEB_PID=""
PYTHON_PID=""

# Cleanup when stopped
cleanup() {
    echo ""
    echo "Stopping Forex Signal Platform..."

    for PID in "$API_PID" "$WEB_PID" "$PYTHON_PID"; do
        if [[ -n "$PID" ]]; then
            kill "$PID" 2>/dev/null || true
        fi
    done

    wait 2>/dev/null || true

    echo "All development processes stopped."
}

trap cleanup EXIT INT TERM

echo "======================================"
echo "       FOREX SIGNAL PLATFORM"
echo "======================================"

# Check dependencies
for CMD in go npm; do
    if ! command -v "$CMD" >/dev/null 2>&1; then
        echo "ERROR: $CMD is not installed."
        exit 1
    fi
done

# Check project structure
if [[ ! -f "go.mod" ]]; then
    echo "ERROR: go.mod not found in project root."
    exit 1
fi

if [[ ! -f "web/package.json" ]]; then
    echo "ERROR: web/package.json not found."
    exit 1
fi

if [[ ! -d "web/node_modules" ]]; then
    echo "Frontend dependencies are missing."
    echo "Run: make setup"
    exit 1
fi

# Start Go backend
echo "[1/3] Starting Go backend..."

go run ./cmd/server &
API_PID=$!

# Start Vue frontend
echo "[2/3] Starting Vue frontend on port 3000..."

(
    cd web
    npm run dev -- --host 0.0.0.0 --port 3000 --strictPort
) &
WEB_PID=$!

# Optional Python service
if [[ -n "${PYTHON_ENTRY:-}" ]]; then

    if [[ ! -f "python/$PYTHON_ENTRY" ]]; then
        echo "ERROR: Python entry point not found: python/$PYTHON_ENTRY"
        exit 1
    fi

    if [[ ! -x "python/.venv/bin/python" ]]; then
        echo "ERROR: Python virtual environment not found."
        echo "Run: make python-setup"
        exit 1
    fi

    echo "[3/3] Starting Python service..."

    (
        cd python
        .venv/bin/python "$PYTHON_ENTRY"
    ) &
    PYTHON_PID=$!

else
    echo "[3/3] Python service not configured; skipping."
fi

echo ""
echo "======================================"
echo "       PLATFORM STARTED"
echo "======================================"
echo "Backend:  Running Go server"
echo "Frontend: http://localhost:3000"

if [[ -n "$PYTHON_PID" ]]; then
    echo "Python:   Running $PYTHON_ENTRY"
fi

echo ""
echo "Press CTRL+C to stop all services."
echo ""

# Monitor processes so the script exits if a service crashes
while true; do
    for PID in "$API_PID" "$WEB_PID" "$PYTHON_PID"; do
        if [[ -n "$PID" ]] && ! kill -0 "$PID" 2>/dev/null; then
            echo "ERROR: A development service stopped unexpectedly."
            exit 1
        fi
    done

    sleep 2
done