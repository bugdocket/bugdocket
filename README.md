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

Open http://localhost:5173 — setup wizard, then DSN on the DSN page. Point a Sentry SDK at that DSN (`http://127.0.0.1:8080/...`).

OpenAPI spec is `backend/docs/openapi.yaml`. After changing it: `make generate-api`.

Schema ER diagram is `docs/schema.md` (Mermaid). After a migration: `make erd`.
