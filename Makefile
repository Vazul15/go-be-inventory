.DEFAULT_GOAL := postgres
SHELL := bash
.SHELLFLAGS := -eu -o pipefail -c
.DELETE_ON_ERROR:

PORT ?= 8091

IMAGE ?= go-be-inventory
IMAGE_TAG ?= dev

REGISTRY ?= anonymous-proxy-do-registry-1-docker-io.otpnexus.hu/library
GO_BUILDER ?= $(REGISTRY)/golang:1.27.5-bookworm
POSTGRES_IMAGE ?= $(REGISTRY)/postgres:16-alpine
POSTGRES_PORT ?= 5432
PRODUCTS_MIGRATIONS ?= ../products/internal/connector/db/migrations
PG_PASSWORD = $$(podman exec inventory-postgres printenv POSTGRES_PASSWORD)

.PHONY: postgres migrate image image-run


# Apply the products schema required by inventory to the local database.
migrate: postgres
	@PGPASSWORD="$(PG_PASSWORD)" GOOSE_DRIVER=postgres GOOSE_DBSTRING="postgres://postgres@127.0.0.1:$(POSTGRES_PORT)/inventory?sslmode=disable" \
		go run github.com/pressly/goose/v3/cmd/goose@v3.27.3 -dir "$(PRODUCTS_MIGRATIONS)" up

# Build the inventory image.
image: migrate
	go mod download
	podman build --build-arg GO_BUILDER="$(GO_BUILDER)" \
		-v "$$(go env GOMODCACHE):/go/pkg/mod:ro" -t "$(IMAGE):$(IMAGE_TAG)" .

# Run inventory on the PostgreSQL network.
image-run: image
	@DB_URL="postgres://postgres@inventory-postgres:5432/inventory?sslmode=disable" PGPASSWORD="$(PG_PASSWORD)" \
	podman run --rm --network inventory-local -p "127.0.0.1:$(PORT):8090" -e DB_URL -e PGPASSWORD \
		"$(IMAGE):$(IMAGE_TAG)"
