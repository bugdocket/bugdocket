#!/usr/bin/env bash
# Boot a built bugdocket image against throwaway Postgres, check health,
# and write upgrade.sql for the next release's migration test.
set -euo pipefail

IMAGE="${IMAGE:?IMAGE is required}"
VERSION="${VERSION:?VERSION is required}"
OUT="${OUT:?OUT is required}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

PG_NAME="${PG_NAME:-bugdocket-release-pg}"
APP_NAME="${APP_NAME:-bugdocket-release-app}"
NET_NAME="${NET_NAME:-bugdocket-release}"
HOST_PORT="${HOST_PORT:-18090}"
SECRET_KEY="${SECRET_KEY:-release-smoke-secret-key-not-for-prod}"

cleanup() {
  docker rm -f "$APP_NAME" "$PG_NAME" >/dev/null 2>&1 || true
  docker network rm "$NET_NAME" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker network create "$NET_NAME" >/dev/null
docker run -d --name "$PG_NAME" --network "$NET_NAME" \
  -e POSTGRES_USER=bugdocket \
  -e POSTGRES_PASSWORD=bugdocket \
  -e POSTGRES_DB=bugdocket \
  postgres:17 >/dev/null

ready=0
for i in $(seq 1 60); do
  if docker exec "$PG_NAME" psql -U bugdocket -d bugdocket -c 'SELECT 1' >/dev/null 2>&1; then
    # The image starts a temporary server during initdb, then restarts.
    sleep 1
    if docker exec "$PG_NAME" psql -U bugdocket -d bugdocket -c 'SELECT 1' >/dev/null 2>&1; then
      ready=1
      break
    fi
  fi
  sleep 0.25
done
if [ "$ready" -ne 1 ]; then
  echo "postgres did not become ready" >&2
  docker logs "$PG_NAME" >&2 || true
  exit 1
fi

docker run -d --name "$APP_NAME" --network "$NET_NAME" \
  -p "127.0.0.1:${HOST_PORT}:8080" \
  -e DATABASE_URL="postgres://bugdocket:bugdocket@${PG_NAME}:5432/bugdocket?sslmode=disable" \
  -e SECRET_KEY="$SECRET_KEY" \
  -e LISTEN=0.0.0.0:8080 \
  -e PUBLIC_URL="http://127.0.0.1:${HOST_PORT}" \
  "$IMAGE" >/dev/null

health=""
for i in $(seq 1 60); do
  if health=$(curl -fsS "http://127.0.0.1:${HOST_PORT}/api/health" 2>/dev/null); then
    break
  fi
  if ! docker inspect -f '{{.State.Running}}' "$APP_NAME" | grep -qx true; then
    echo "image exited before becoming healthy" >&2
    docker logs "$APP_NAME" >&2 || true
    exit 1
  fi
  if [ "$i" -eq 60 ]; then
    echo "image did not become healthy" >&2
    docker logs "$APP_NAME" >&2 || true
    exit 1
  fi
  sleep 0.5
done

got=$(printf '%s' "$health" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("version",""))')
if [ "$got" != "$VERSION" ]; then
  echo "health version $got, want $VERSION" >&2
  exit 1
fi

password=$(docker logs "$APP_NAME" 2>&1 | python3 -c 'import re,sys; m=re.search(r"password=([0-9a-f]{64})", sys.stdin.read());
print(m.group(1) if m else "")')
if [ -z "$password" ]; then
  echo "admin password not in image logs" >&2
  docker logs "$APP_NAME" >&2 || true
  exit 1
fi

BASE_URL="http://127.0.0.1:${HOST_PORT}" \
ADMIN_PASSWORD="$password" \
PG_CONTAINER="$PG_NAME" \
OUT="$OUT" \
ORIGIN="http://127.0.0.1:${HOST_PORT}" \
  "$ROOT/scripts/seed-upgrade-dump.sh"

echo "smoke ok $VERSION"
