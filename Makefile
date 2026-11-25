# Local bugdocket. From this directory: make dev
# From the workspace root: make -C bugdocket dev

.PHONY: dev stop postgres generate-api help
.DEFAULT_GOAL := dev

dev:
	./scripts/dev.sh

stop:
	./scripts/stop.sh

postgres:
	docker compose up -d

generate-api:
	cd frontend && npm run generate:api

help:
	@echo "make dev           Postgres + API (:8080) + UI (:5173)"
	@echo "make stop          Stop API and UI (Postgres stays up)"
	@echo "make postgres      Start Postgres only"
	@echo "make generate-api  Regenerate frontend/src/lib/api-schema.ts from OpenAPI"
