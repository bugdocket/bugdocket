# Local bugdocket. From this directory: make dev
# From the workspace root: make -C bugdocket dev

.PHONY: dev stop postgres image image-up generate-api erd help
.DEFAULT_GOAL := dev

IMAGE ?= bugdocket:local

dev:
	./scripts/dev.sh

stop:
	./scripts/stop.sh

postgres:
	docker compose up -d

image:
	docker build -t $(IMAGE) .

image-up:
	docker compose --profile app up --build

generate-api:
	cd frontend && npm run generate:api

erd:
	cd backend && go run ./cmd/erd

help:
	@echo "make dev           Postgres + API (:8080) + UI (:5173)"
	@echo "make stop          Stop API and UI (Postgres stays up)"
	@echo "make postgres      Start Postgres only"
	@echo "make image         Build the app image (Postgres not included)"
	@echo "make image-up      Build and run the app image + Postgres"
	@echo "make generate-api  Regenerate frontend/src/lib/api-schema.ts from OpenAPI"
	@echo "make erd           Regenerate docs/schema.md from the live database"
