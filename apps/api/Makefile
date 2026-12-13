# Load the repo-level .env (DB_URL is required, see .env.example).
-include ../../.env
export

GOOSE = GOOSE_DRIVER=postgres GOOSE_DBSTRING="$(DB_URL)" GOOSE_MIGRATION_DIR=migrations go tool goose

.PHONY: run test-unit test-integration migrate-up migrate-down migrate-status migrate-create check-env

run: check-env            ## Start the API (loads ../../.env)
	@go run ./cmd/api

test-unit:                ## Unit tests (no Docker needed)
	@go test -race ./...

test-integration: check-env ## Integration tests against real PostgreSQL
	@go test -race -tags=integration -count=1 -v ./migrations

check-env:
	@test -n "$(DB_URL)" || (echo "DB_URL is required, see .env.example" && exit 1)

migrate-up: check-env     ## Apply all pending migrations
	@$(GOOSE) up

migrate-down: check-env   ## Roll back the most recent migration
	@$(GOOSE) down

migrate-status: check-env ## Show applied/pending migrations
	@$(GOOSE) status

migrate-create:           ## Create a new migration: make migrate-create name=add_foo
	@test -n "$(name)" || (echo "usage: make migrate-create name=<snake_case_name>" && exit 1)
	@$(GOOSE) -s create $(name) sql
