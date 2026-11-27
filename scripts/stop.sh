#!/usr/bin/env bash
# Stop API and UI started by scripts/dev.sh.
# Local Postgres started by make dev is left running.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
STATE_DIR="$ROOT/.local"

kill_pidfile() {
  local file=$1
  if [ ! -f "$file" ]; then
    return 0
  fi
  local pid
  pid="$(cat "$file")"
  if [ -n "$pid" ] && kill -0 "$pid" >/dev/null 2>&1; then
    kill "$pid" >/dev/null 2>&1 || true
  fi
  rm -f "$file"
}

kill_pidfile "$STATE_DIR/api.pid"
kill_pidfile "$STATE_DIR/ui.pid"

# If pid files are stale, drop listeners we own on the local ports.
stop_port() {
  local port=$1
  local pid
  pid="$(lsof -nP -iTCP:"$port" -sTCP:LISTEN -t 2>/dev/null | head -n 1 || true)"
  if [ -z "${pid:-}" ]; then
    return 0
  fi
  local cmd
  cmd="$(ps -p "$pid" -o comm= 2>/dev/null || true)"
  case "$cmd" in
  server | go | node | vite | *go-build*) kill "$pid" >/dev/null 2>&1 || true ;;
  esac
}
stop_port 8080
stop_port 5173

echo "API and UI stopped. Local Postgres is still running."
