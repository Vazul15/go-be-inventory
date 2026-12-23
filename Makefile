.DEFAULT_GOAL := help
SHELL := bash
.SHELLFLAGS := -eu -o pipefail -c
.DELETE_ON_ERROR:

PORT ?= 8091

BINARY := inventory
IMAGE ?= go-be-inventory
IMAGE_TAG ?= dev

POSTGRES_IMAGE ?= docker.io/library/postgres:16-alpine
export PORT IMAGE POSTGRES_IMAGE

.PHONY: help build test test-postgres run generate image image-run



# Run tests for all three Go modules.
test:
	go test ./...
	go -C pkg/restserver test ./...
	go -C pkg/logger test ./...

# Exercise migrations, repository writes and availability reads in PostgreSQL.
test-postgres:
	@if [[ -z "$${INVENTORY_TEST_DB_URL:-}" ]]; then \
		export POSTGRES_PASSWORD=$$(openssl rand -hex 24); \
		container=$$(podman run -d -e POSTGRES_PASSWORD -p 127.0.0.1::5432 "$$POSTGRES_IMAGE"); \
		trap 'podman rm -f -v "$$container" >/dev/null' EXIT; \
		timeout 60 podman exec "$$container" sh -ec 'until pg_isready -q -h 127.0.0.1 -U postgres; do sleep 1; done'; \
		address=$$(podman port "$$container" 5432/tcp); \
		export INVENTORY_TEST_DB_URL="postgres://postgres:$${POSTGRES_PASSWORD}@$${address}/postgres?sslmode=disable"; \
	fi; \
	go test -count=1 -race ./cmd ./internal/connector/db/inventoryRepository


# Regenerate the repository bindings after changing SQL.
generate:
	sqlc generate

image:
	podman build \
		-t $(IMAGE):$(IMAGE_TAG) \
		.

# Run the local inventory image with the exported PostgreSQL URL.
image-run:
	podman run --rm --pull=never \
		-p $(PORT):8090" \
		-e DB_URL \
		"$(IMAGE):$(IMAGE_TAG)"

# Build the inventory binary.
build:
	@mkdir -p bin
	CGO_ENABLED=$(CGO_ENABLED) go build \
		-trimpath \
		-ldflags "-s -w" \
		-o bin/$(BINARY) \
		./cmd

run: build
	CGO_ENABLED=$(CGO_ENABLED) ./bin/$(BINARY)