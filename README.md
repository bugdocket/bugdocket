# bugdocket

Self-hosted error tracker. Open source under the [MIT License](LICENSE).

Paste a DSN into a Sentry client SDK. The first exception is an issue: grouped, counted, with a release and a stack, in a state you can mute, resolve, or assign. bugdocket does not store traces, replays, or logs. It is not affiliated with Functional Software, Inc. (Sentry).

`make dev` starts a loopback-only Postgres container when `DATABASE_URL` is unset, and writes a local `SECRET_KEY` to `.local/secret_key` when that env is unset. Those are laptop helpers, not how you run the app in production. Production is: bring your own Postgres, set `DATABASE_URL` and `SECRET_KEY`, and set `PUBLIC_URL` to the HTTPS origin users hit (typically an ALB). Losing `SECRET_KEY` means re-entering Slack and Linear keys and rotating ingest DSNs.

## Run

From this directory:

```bash
make dev
```

If this tree sits inside a parent workspace: `make -C bugdocket dev`. Ctrl+C or `make stop` stops the API and UI; local Postgres stays up.

To pin variables without exporting them in the shell, put them in `.env` here, or in a parent `.env` if you use a workspace layout (both gitignored). This directory’s `.env` wins over the parent file; variables already in the environment win over both. `make dev` and `make erd` load those files.

```
DATABASE_URL='postgres://USER:PASSWORD@127.0.0.1:5432/bugdocket?sslmode=disable'
SECRET_KEY='at-least-32-characters-long-secret'
```

- UI: http://localhost:5173
- API: http://127.0.0.1:8080
- Swagger: http://127.0.0.1:8080/swagger/ (also proxied at http://localhost:5173/swagger/)

Open http://localhost:5173 — sign in as `admin@bugdocket` with the password the API printed, finish the setup form, then copy the DSN. Point a Sentry SDK at that DSN (`http://127.0.0.1:8080/...`). New passwords (setup, invite, change) must be at least 10 characters.

If 8080 or 5173 is already bound: `make stop` then `make dev`.

### Make targets

| Target | What it does |
|---|---|
| `make dev` | API + Vite UI. Starts loopback Postgres and a local `SECRET_KEY` if those env vars are unset |
| `make stop` | Stops API and UI. Postgres stays up |
| `make image` | Builds `bugdocket:local` (override with `IMAGE=…`) |
| `make generate-api` | Regenerates `frontend/src/lib/api-schema.ts` from `backend/docs/openapi.yaml` |
| `make erd` | Regenerates `docs/schema.md` from the live database |

## Configuration

The process reads the environment. Required in production: `DATABASE_URL` and `SECRET_KEY`. Everything else has a default that is safe for `make dev` on a laptop.

### Required in production

| Variable | Default | Purpose |
|---|---|---|
| `DATABASE_URL` | none (required) | Postgres URL. User and password must be in the URL, or in `PGUSER` / `PGPASSWORD`. The process migrates on start. |
| `SECRET_KEY` | none (required; `make dev` writes `.local/secret_key`) | At least 32 characters. HKDF + AES-GCM for Slack, Linear, and ingest DSN secrets. Keep it stable across deploys. |

### How the app is reached

| Variable | Default | Purpose |
|---|---|---|
| `PUBLIC_URL` | `http://127.0.0.1:8080` | Public origin of the API (and of the UI when the image serves both). Used in external ingest DSNs, Slack issue links (if `FRONTEND_ORIGIN` is empty), cookie `Secure` (on only when this is `https://…`), and CSRF/CORS allowlist. On ECS set this to the HTTPS URL in front of the load balancer, even if the container speaks HTTP. |
| `FRONTEND_ORIGIN` | `http://localhost:5173` | Browser origin of the SPA. Slack notification links prefer this over `PUBLIC_URL`. CSRF and CORS allow it when it is `https://…`, or when `PUBLIC_URL` is local HTTP. The default localhost origin is **not** allowed when `PUBLIC_URL` is HTTPS — set this to the real UI origin if the UI is on a different host than the API. |
| `LISTEN` | `127.0.0.1:8080` locally; the image sets `0.0.0.0:8080` | Bind address for the API, UI, and public ingest. Loopback for `make dev`; all interfaces in the image so a load balancer can reach the task. |
| `INGEST_URL` | empty | Origin written into internal DSNs (`https://ingest.bugs.internal`). Scheme, host, and an optional trailing slash only: a user, path, query, or fragment is rejected. Leave empty when every key is external. May be set before `INGEST_LISTEN` so the DSN can be copied first; an internal key still accepts nothing until the private port is open. |
| `INGEST_LISTEN` | empty | Second bind, for example `0.0.0.0:8081`. Serves ingest and `/api/health` only. Publish this port on an internal load balancer, not the public one. Requires `INGEST_URL`. It must be a different socket from `LISTEN`, including when one address is a wildcard (`0.0.0.0:8080` and `:8080` are the same socket). |
| `UI_DIR` | empty locally; the image sets `/ui` | Directory of the built SPA. Empty means the API does not serve the UI (`make dev` uses Vite on :5173). |

### Proxies, cookies, and CSRF

Cookie `bugdocket_session` is HttpOnly, SameSite=Lax, 30 days. `Secure` follows `PUBLIC_URL` (HTTPS → Secure). Mutations that send that cookie must present `Origin` or `Referer` in the allowlist (`PUBLIC_URL` origin, plus `FRONTEND_ORIGIN` as above). Bearer tokens and Sentry ingest (`/envelope/`, `/store/`) skip the Origin check so curl and SDKs keep working.

Login (per IP and email) and invite accept (per IP) share a database throttle: 10 failures in 15 minutes, then 429. Client IP is `X-Forwarded-For` only when the peer is a trusted proxy.

| Variable | Default | Purpose |
|---|---|---|
| `TRUSTED_PROXIES` | `10.0.0.0/8,172.16.0.0/12,192.168.0.0/16` | Comma-separated CIDRs Gin may treat as reverse proxies. Loopback is not in the default, so a laptop ignores `X-Forwarded-For`. An ALB in a VPC is typically RFC1918, so the real client IP is used for the throttle. Set `none` or `off` to never trust forwarded headers. |

### Optional

| Variable | Default | Purpose |
|---|---|---|
| `PGUSER` / `PGPASSWORD` | empty | Used only when the user or password is missing from `DATABASE_URL`. |
| `SLACK_API_BASE` | Slack’s public API | Override Slack HTTP base (e2e fake Slack). |
| `LINEAR_API_BASE` | `https://api.linear.app/graphql` | Override Linear GraphQL endpoint (e2e fake Linear). |
| `BUGDOCKET_API_ORIGIN` | `http://127.0.0.1:8080` | Vite-only: where the UI proxy sends `/api`. `make dev` leaves this unset. |
| `IMAGE` | `bugdocket:local` | Make variable for `make image`, not a process env. |

`make dev` helper only (ignored when `DATABASE_URL` is already set): `DEV_PG_CONTAINER` (default `bugdocket-dev-pg`), `DEV_PG_IMAGE` (`postgres:17`), `DEV_PG_HOST` (`127.0.0.1`), `DEV_PG_PORT` (`5432`), `DEV_PG_VOLUME` (`bugdocket-dev-pg`).

## Docker image / ECS

The app image is a single static binary plus the UI. Postgres is not in the image. The image listens on `0.0.0.0:8080` and serves the UI from `/ui`.

```bash
make image
docker run --rm -p 8080:8080 -e DATABASE_URL -e SECRET_KEY -e PUBLIC_URL=http://127.0.0.1:8080 bugdocket:local
```

The manual Release workflow publishes a GitHub Release and `ghcr.io/bugdocket/bugdocket` (`:latest` and `:vX.Y.Z`) for `linux/amd64` and `linux/arm64`.

[`deploy/compose.yaml`](deploy/compose.yaml) runs that image with Postgres 17 and Caddy. Copy [`deploy/.env.example`](deploy/.env.example) to `deploy/.env`, set `SECRET_KEY`, `POSTGRES_PASSWORD`, `PUBLIC_URL`, and `SITE_ADDRESS`, then from `deploy/`:

```bash
docker compose up -d
```

The install guide is [www.bugdocket.com/docs/install-compose](https://www.bugdocket.com/docs/install-compose).

Cloud (ECS or analogue): your own Postgres; `DATABASE_URL` and `SECRET_KEY`; `PUBLIC_URL=https://bugs.example.com` (the HTTPS name on the public load balancer); `FRONTEND_ORIGIN` only if the UI is a different HTTPS origin. Leave `TRUSTED_PROXIES` at the RFC1918 default unless the load balancer is not in those ranges.

To keep error traffic on a private network, set `INGEST_LISTEN` (a second port on the task) and `INGEST_URL` (the private origin in front of that port). Point an internal load balancer at `INGEST_LISTEN` and do not publish that port on the public load balancer. Each ingest key is external (public listener), internal (private listener), or both. Existing keys stay external. An internal key is refused on the public listener even when the private port is not open.

## Schema and OpenAPI

OpenAPI spec is `backend/docs/openapi.yaml`. After changing it: `make generate-api`.

Schema ER diagram is `docs/schema.md` (Mermaid). After a migration: `make erd` (uses `DATABASE_URL`, or the same local Postgres helper as `make dev`). Migrations live in `backend/migrations/` and run on API start.

## Licence

See [LICENSE](LICENSE), [NOTICE](NOTICE), and [TRADEMARK.md](TRADEMARK.md). Contributions are under the same terms ([CONTRIBUTING.md](CONTRIBUTING.md)).

Sentry is a trademark of Functional Software, Inc. Slack is a trademark of Slack Technologies, LLC. Linear is a trademark of Linear Orbit, Inc.
