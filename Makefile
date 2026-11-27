# Local bugdocket. From this directory: make dev
# From the workspace root: make -C bugdocket dev

.PHONY: dev stop image generate-api erd help
.DEFAULT_GOAL := dev

IMAGE ?= bugdocket:local

dev:
	./scripts/dev.sh

stop:
	./scripts/stop.sh

image:
	docker build -t $(IMAGE) .

generate-api:
	cd frontend && npm run generate:api

erd:
	cd backend && go run ./cmd/erd

help:
	@echo "make dev           API (:8080) + UI (:5173). Requires DATABASE_URL"
	@echo "make stop          Stop API and UI"
	@echo "make image         Build the app image (no Postgres)"
	@echo "make generate-api  Regenerate frontend/src/lib/api-schema.ts from OpenAPI"
	@echo "make erd           Regenerate docs/schema.md from the live database"
