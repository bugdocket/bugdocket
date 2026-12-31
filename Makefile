# Local bugdocket. From this directory: make dev
# From the workspace root: make -C bugdocket dev

.PHONY: dev stop image generate-api erd lint test build check help
.DEFAULT_GOAL := dev

IMAGE ?= bugdocket:local
VERSION ?= dev

dev:
	./scripts/dev.sh

stop:
	./scripts/stop.sh

image:
	docker build --build-arg VERSION=$(VERSION) -t $(IMAGE) .

generate-api:
	cd frontend && npm run generate:api

erd:
	. ./scripts/dev-env.sh && . ./scripts/dev-postgres.sh && cd backend && go run ./cmd/erd

lint:
	cd backend && test -z "$$(gofmt -l .)" && go vet ./...
	cd frontend && npm run lint

test:
	cd backend && go test -race ./...
	cd frontend && npm run test

build:
	cd backend && go build -trimpath -o /dev/null ./cmd/server ./cmd/erd
	cd frontend && npm run build

check: lint test build

help:
	@echo "make dev           API (:8080) + UI (:5173); local Postgres/SECRET_KEY if unset"
	@echo "make stop          Stop API and UI (Postgres stays up)"
	@echo "make image         Build the app image (no Postgres)"
	@echo "make generate-api  Regenerate frontend/src/lib/api-schema.ts from OpenAPI"
	@echo "make erd           Regenerate docs/schema.md from the live database"
	@echo "make lint          gofmt, go vet, oxlint"
	@echo "make test          Go tests with -race (Docker Postgres) and Vitest"
	@echo "make build         Compile the API and the UI"
	@echo "make check         lint + test + build"
