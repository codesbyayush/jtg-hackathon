-include .env
export

MIGRATIONS_DIR ?= ./db/migrations
GOOSE_DRIVER ?= postgres
GOOSE_DBSTRING ?= $(DATABASE_URL)

.PHONY: migrate-up migrate-down migrate-status migrate-create migrate-reset sqlc-generate docker-up docker-down docker-logs test

migrate-up:
	goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" up

migrate-down:
	goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" down

migrate-status:
	goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" status

migrate-create:
	@read -p "Migration name: " name; \
	goose -dir $(MIGRATIONS_DIR) -s create $$name sql

migrate-reset:
	goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" reset

sqlc-generate:
	docker run --rm -v $(shell pwd):/src:z -w /src sqlc/sqlc generate

docker-up:
	docker compose up -d postgres qdrant

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f postgres qdrant

test:
	CGO_ENABLED=0 go test ./...
