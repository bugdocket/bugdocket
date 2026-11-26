#!/usr/bin/env bash
# Start Postgres, the Go API, and the Vite UI together. Ctrl+C (or make stop) kills API + UI.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

API_HOST=127.0.0.1
API_PORT=8080
UI_HOST=127.0.0.1
UI_PORT=5173
STATE_DIR="$ROOT/.local"

port_in_use() {
  nc -z "$1" "$2" >/dev/null 2>&1 && return 0
  # Vite binds localhost, which can be ::1 while this check uses 127.0.0.1.
  [ "$1" = 127.0.0.1 ] && nc -z localhost "$2" >/dev/null 2>&1
}

die_if_port() {
  local host=$1 port=$2 name=$3
  if port_in_use "$host" "$port"; then
    echo "$name already listening on $host:$port. Stop it first (make stop)." >&2
    exit 1
  fi
}

wait_for() {
  local host=$1 port=$2 name=$3
  local i=0
  while ! port_in_use "$host" "$port"; do
    i=$((i + 1))
    if [ "$i" -gt 80 ]; then
      echo "timed out waiting for $name on $host:$port" >&2
      exit 1
    fi
    sleep 0.25
  done
}

mkdir -p "$STATE_DIR"
die_if_port "$API_HOST" "$API_PORT" "API"
die_if_port "$UI_HOST" "$UI_PORT" "UI"

echo "Postgres…"
docker compose up -d
i=0
until docker compose exec -T postgres pg_isready -U bugdocket -d bugdocket >/dev/null 2>&1; do
  i=$((i + 1))
  if [ "$i" -gt 40 ]; then
    echo "timed out waiting for Postgres" >&2
    exit 1
  fi
  sleep 0.5
done

if [ ! -d "$ROOT/frontend/node_modules" ]; then
  echo "npm install…"
  (cd "$ROOT/frontend" && npm install)
fi

api_pid=""
ui_pid=""
cleanup() {
  trap - EXIT INT TERM
  if [ -n "$api_pid" ]; then kill "$api_pid" >/dev/null 2>&1 || true; fi
  if [ -n "$ui_pid" ]; then kill "$ui_pid" >/dev/null 2>&1 || true; fi
  wait >/dev/null 2>&1 || true
  rm -f "$STATE_DIR/api.pid" "$STATE_DIR/ui.pid"
}
trap cleanup EXIT INT TERM

echo "API  http://127.0.0.1:8080  (Swagger /swagger/)"
(
  cd "$ROOT/backend"
  export DATABASE_URL="${DATABASE_URL:-postgres://bugdocket:bugdocket@127.0.0.1:5432/bugdocket?sslmode=disable}"
  export PUBLIC_URL="${PUBLIC_URL:-http://127.0.0.1:8080}"
  export FRONTEND_ORIGIN="${FRONTEND_ORIGIN:-http://localhost:5173}"
  exec go run ./cmd/server
) &
api_pid=$!
echo "$api_pid" >"$STATE_DIR/api.pid"
wait_for "$API_HOST" "$API_PORT" "API"

echo "UI   http://localhost:5173"
(
  cd "$ROOT/frontend"
  exec npm run dev
) &
ui_pid=$!
echo "$ui_pid" >"$STATE_DIR/ui.pid"
wait_for "$UI_HOST" "$UI_PORT" "UI"

echo "Ready. Ctrl+C stops API and UI; Postgres stays up."
wait
