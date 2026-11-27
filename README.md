# bugdocket (local)

Self-hosted error tracker. This tree is for your machine only. There is no GitHub remote, and nothing here should be pushed.

## Run

From this directory (or `make -C bugdocket dev` from the workspace root):

```bash
make dev
```

That starts Postgres (Docker), the Go API, and the Vite UI. Ctrl+C or `make stop` stops the API and UI; Postgres stays up.

- UI: http://localhost:5173
- API: http://127.0.0.1:8080
- Swagger: http://127.0.0.1:8080/swagger/ (also proxied at http://localhost:5173/swagger/)

Open http://localhost:5173 — sign in as `admin@bugdocket` with the password the API printed, finish the setup form, then copy the DSN. Point a Sentry SDK at that DSN (`http://127.0.0.1:8080/...`).

## Docker image

The app image is a single static binary plus the UI. Postgres is not in the image.

```bash
make image
```

That builds `bugdocket:local` from `scratch`. To run it against Compose Postgres:

```bash
make image-up
```

Then the UI and API are both on http://127.0.0.1:8080. `DATABASE_URL` must point at a running Postgres; the image will not start one.

OpenAPI spec is `backend/docs/openapi.yaml`. After changing it: `make generate-api`.

Schema ER diagram is `docs/schema.md` (Mermaid). After a migration: `make erd`.
