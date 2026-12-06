#!/usr/bin/env bash

set -Eeuo pipefail

# Project root
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# ── Load .env ─────────────────────────────────────────────────────────────
if [[ -f ".env" ]]; then
    echo "Loading .env..."
    while IFS= read -r line || [[ -n "${line:-}" ]]; do
        # Skip comments and blank lines
        [[ "$line" =~ ^[[:space:]]*# ]] && continue
        [[ -z "${line//[[:space:]]/}" ]] && continue
        # Only export valid KEY=VALUE pairs
        if [[ "$line" =~ ^[A-Za-z_][A-Za-z0-9_]*= ]]; then
            export "$line"
        fi
    done < .env
fi

# ── Process IDs ───────────────────────────────────────────────────────────
API_PID=""
WEB_PID=""
PYTHON_PID=""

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

for CMD in go npm; do
    if ! command -v "$CMD" >/dev/null 2>&1; then
        echo "ERROR: $CMD is not installed."
        exit 1
    fi
done

[[ ! -f "go.mod" ]]          && { echo "ERROR: go.mod not found."; exit 1; }
[[ ! -f "web/package.json" ]] && { echo "ERROR: web/package.json not found."; exit 1; }
[[ ! -d "web/node_modules" ]] && { echo "Run: make setup"; exit 1; }

# ── Build and start Go backend ────────────────────────────────────────────
echo "[1/3] Building Go backend..."
mkdir -p bin
go build -o bin/forex-api ./cmd/server
echo "Starting Go backend..."
./bin/forex-api &
API_PID=$!

# ── Start Vue frontend ────────────────────────────────────────────────────
echo "[2/3] Starting Vue frontend on port 3000..."
(
    cd web
    exec ./node_modules/.bin/vite
) &
WEB_PID=$!

# ── Optional Python service ───────────────────────────────────────────────
if [[ -n "${PYTHON_ENTRY:-}" ]]; then
    [[ ! -f "python/$PYTHON_ENTRY" ]] && { echo "ERROR: python/$PYTHON_ENTRY not found."; exit 1; }
    [[ ! -x "python/.venv/bin/python" ]] && { echo "Run: make python-setup"; exit 1; }
    echo "[3/3] Starting Python service..."
    (cd python && .venv/bin/python "$PYTHON_ENTRY") &
    PYTHON_PID=$!
else
    echo "[3/3] Python service not configured; skipping."
fi

echo ""
echo "======================================"
echo "       PLATFORM STARTED"
echo "======================================"
echo "Backend:  :8080"
echo "Frontend: http://localhost:3000"
[[ -n "$PYTHON_PID" ]] && echo "Python:   $PYTHON_ENTRY"
echo ""
echo "Press CTRL+C to stop all services."
echo ""

while true; do
    for PID in "$API_PID" "$WEB_PID" "$PYTHON_PID"; do
        if [[ -n "$PID" ]] && ! kill -0 "$PID" 2>/dev/null; then
            echo "ERROR: A service stopped unexpectedly."
            exit 1
        fi
    done
    sleep 2
done
