#!/bin/sh
# Loopback-only Postgres for `make dev` / `make erd`. Source this file.
# If DATABASE_URL is already set, leave it. Otherwise start or reuse the
# bugdocket-dev-pg container and export DATABASE_URL for this process.

DEV_PG_CONTAINER="${DEV_PG_CONTAINER:-bugdocket-dev-pg}"
DEV_PG_IMAGE="${DEV_PG_IMAGE:-postgres:17}"
DEV_PG_USER=bugdocket
DEV_PG_PASSWORD=bugdocket
DEV_PG_DB=bugdocket
DEV_PG_HOST="${DEV_PG_HOST:-127.0.0.1}"
DEV_PG_PORT="${DEV_PG_PORT:-5432}"
DEV_PG_VOLUME="${DEV_PG_VOLUME:-bugdocket-dev-pg}"

if [ -n "${DATABASE_URL:-}" ]; then
	return 0 2>/dev/null || exit 0
fi

if ! command -v docker >/dev/null 2>&1; then
	echo "DATABASE_URL is unset and docker is not on PATH. Point DATABASE_URL at an existing Postgres, or install Docker." >&2
	return 1 2>/dev/null || exit 1
fi

if ! docker info >/dev/null 2>&1; then
	echo "DATABASE_URL is unset and Docker is not running. Start Docker, or point DATABASE_URL at an existing Postgres." >&2
	return 1 2>/dev/null || exit 1
fi

dev_pg_port_busy() {
	nc -z "$DEV_PG_HOST" "$DEV_PG_PORT" >/dev/null 2>&1
}

dev_pg_exists() {
	docker inspect "$DEV_PG_CONTAINER" >/dev/null 2>&1
}

dev_pg_running() {
	[ "$(docker inspect -f '{{.State.Running}}' "$DEV_PG_CONTAINER" 2>/dev/null || true)" = "true" ]
}

if dev_pg_running; then
	:
elif dev_pg_exists; then
	if dev_pg_port_busy; then
		echo "127.0.0.1:${DEV_PG_PORT} is in use; cannot start ${DEV_PG_CONTAINER}. Set DATABASE_URL to that database, or free the port." >&2
		return 1 2>/dev/null || exit 1
	fi
	echo "Starting local Postgres (${DEV_PG_CONTAINER})…"
	docker start "$DEV_PG_CONTAINER" >/dev/null
else
	if dev_pg_port_busy; then
		echo "127.0.0.1:${DEV_PG_PORT} is already in use. Set DATABASE_URL to that database, or free the port." >&2
		return 1 2>/dev/null || exit 1
	fi
	echo "Starting local Postgres (${DEV_PG_CONTAINER} on ${DEV_PG_HOST}:${DEV_PG_PORT})…"
	docker run -d \
		--name "$DEV_PG_CONTAINER" \
		-e POSTGRES_USER="$DEV_PG_USER" \
		-e POSTGRES_PASSWORD="$DEV_PG_PASSWORD" \
		-e POSTGRES_DB="$DEV_PG_DB" \
		-p "${DEV_PG_HOST}:${DEV_PG_PORT}:5432" \
		-v "${DEV_PG_VOLUME}:/var/lib/postgresql/data" \
		"$DEV_PG_IMAGE" >/dev/null
fi

i=0
until docker exec "$DEV_PG_CONTAINER" pg_isready -U "$DEV_PG_USER" -d "$DEV_PG_DB" >/dev/null 2>&1; do
	i=$((i + 1))
	if [ "$i" -gt 120 ]; then
		echo "timed out waiting for local Postgres in ${DEV_PG_CONTAINER}" >&2
		return 1 2>/dev/null || exit 1
	fi
	sleep 0.25
done

export DATABASE_URL="postgres://${DEV_PG_USER}:${DEV_PG_PASSWORD}@${DEV_PG_HOST}:${DEV_PG_PORT}/${DEV_PG_DB}?sslmode=disable"
