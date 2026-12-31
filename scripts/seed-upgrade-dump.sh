#!/usr/bin/env bash
# Seed a running bugdocket and write a Postgres dump for the upgrade test.
# Used by the Release workflow after the image answers /api/health.
set -euo pipefail

BASE_URL="${BASE_URL:?BASE_URL is required}"
ADMIN_PASSWORD="${ADMIN_PASSWORD:?ADMIN_PASSWORD is required}"
PG_CONTAINER="${PG_CONTAINER:?PG_CONTAINER is required}"
OUT="${OUT:?OUT is required}"
ORIGIN="${ORIGIN:-$BASE_URL}"
PASSWORD="${PASSWORD:-upgrade-password}"

cookie_jar="$(mktemp)"
trap 'rm -f "$cookie_jar"' EXIT

api() {
  local method=$1 path=$2
  shift 2
  curl -fsS -X "$method" "$BASE_URL$path" \
    -H "Origin: $ORIGIN" \
    -H "Content-Type: application/json" \
    -b "$cookie_jar" -c "$cookie_jar" \
    "$@"
}

login=$(api POST /api/login --data "{\"email\":\"admin@bugdocket\",\"password\":\"$ADMIN_PASSWORD\"}")
setup=$(api POST /api/setup --data "{\"name\":\"Owner\",\"password\":\"$PASSWORD\",\"org_name\":\"Upgrade Org\",\"team_name\":\"Core\",\"project_name\":\"App\",\"project_key\":\"APP\"}")
dsn=$(printf '%s' "$setup" | python3 -c 'import json,sys; print(json.load(sys.stdin)["dsn"])')

token_json=$(api POST /api/me/tokens --data "{\"name\":\"upgrade\",\"password\":\"$PASSWORD\"}")
token=$(printf '%s' "$token_json" | python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])')

# DSN is scheme://public:secret@host/dsn_id
python3 - "$dsn" "$BASE_URL" <<'PY'
import sys, urllib.parse, urllib.request
dsn, base = sys.argv[1], sys.argv[2].rstrip("/")
u = urllib.parse.urlparse(dsn)
dsn_id = u.path.lstrip("/")
qs = urllib.parse.urlencode({"sentry_key": u.username, "sentry_secret": u.password})
body = b'{"event_id":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","platform":"python","level":"error","environment":"production","release":"1.0.0","exception":{"values":[{"type":"UpgradeError","value":"upgrade boom"}]}}'
req = urllib.request.Request(
    f"{base}/api/{dsn_id}/store/?{qs}",
    data=body,
    headers={"Content-Type": "application/json"},
    method="POST",
)
with urllib.request.urlopen(req) as resp:
    if resp.status != 200:
        raise SystemExit(f"ingest status {resp.status}")
PY

issues=$(curl -fsS "$BASE_URL/api/issues?status=all&env=all" -H "Authorization: Bearer $token")
issue_id=$(printf '%s' "$issues" | python3 -c 'import json,sys; items=json.load(sys.stdin); items=items["items"] if isinstance(items, dict) else items; assert items, "no issues"; print(items[0]["public_id"])')

curl -fsS -X POST "$BASE_URL/api/issues/$issue_id/comments" \
  -H "Authorization: Bearer $token" \
  -H "Content-Type: application/json" \
  --data '{"body":"upgrade comment"}' >/dev/null

docker exec "$PG_CONTAINER" pg_dump -U bugdocket -d bugdocket --no-owner --no-acl > "$OUT"
test -s "$OUT"
echo "wrote $OUT"
