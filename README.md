# bugdocket (local)

Self-hosted error tracker. This tree is for your machine only. There is no GitHub remote, and nothing here should be pushed.

`make dev` starts a loopback-only Postgres container when `DATABASE_URL` is unset, and writes a local `SECRET_KEY` to `.local/secret_key` when that env is unset. Those are laptop helpers, not how you run the app in production. Point `DATABASE_URL` at a database you already have if you do not want the helper (user and password in the URL, or `PGUSER` and `PGPASSWORD`). Production must set `SECRET_KEY` (32+ characters). Losing it means re-entering Slack and Linear keys and rotating ingest DSNs.

## Run

```bash
make dev
```

From the workspace root: `make -C bugdocket dev`. Ctrl+C or `make stop` stops the API and UI; local Postgres stays up.

To pin `DATABASE_URL` and `SECRET_KEY` without exporting them in the shell, put them in `bugdocket/.env` or the workspace parent `.env` (both gitignored). `bugdocket/.env` wins over the parent file; variables already in the environment win over both.

```
DATABASE_URL='postgres://USER:PASSWORD@127.0.0.1:5432/bugdocket?sslmode=disable'
SECRET_KEY='at-least-32-characters-long-secret'
```

- UI: http://localhost:5173
- API: http://127.0.0.1:8080
- Swagger: http://127.0.0.1:8080/swagger/ (also proxied at http://localhost:5173/swagger/)

Open http://localhost:5173 — sign in as `admin@bugdocket` with the password the API printed, finish the setup form, then copy the DSN. Point a Sentry SDK at that DSN (`http://127.0.0.1:8080/...`).

## Docker image

The app image is a single static binary plus the UI. Postgres is not in the image. Pass `DATABASE_URL` and `SECRET_KEY` when you run it.

```bash
make image
docker run --rm -p 8080:8080 -e DATABASE_URL -e SECRET_KEY -e PUBLIC_URL=http://127.0.0.1:8080 bugdocket:local
```

OpenAPI spec is `backend/docs/openapi.yaml`. After changing it: `make generate-api`.

Schema ER diagram is `docs/schema.md` (Mermaid). After a migration: `make erd` (uses `DATABASE_URL`, or the same local Postgres helper as `make dev`).
