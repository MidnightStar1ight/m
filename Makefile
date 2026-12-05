APP_NAME := sport-nutrition

.PHONY: db-up db-down compose-up compose-up-seeded compose-down migrate-create migrate-up migrate-down migrate-version seed seed-compose api build fmt

all: up

# При запуске up и up-b загружаются только данные фикстур,
# а все предыдущие внесенные данные удаляются!!
up:
	docker compose up

up-b:
	docker compose up --build

down:
	docker compose down

db-up:
	docker compose up -d db

migrate-create:
	@test -n "$(name)" || (echo "usage: make migrate-create name=add_products" && exit 1)
	migrate create -ext sql -dir migrations -seq $(name)

migrate-up:
	go run ./cmd/migrate

migrate-down:
	go run ./cmd/migrate -direction=down -steps=1

migrate-version:
	go run ./cmd/migrate -direction=version

seed:
	go run ./cmd/seed

seed-compose:
	docker compose run --rm backend ./seed

api:
	go run ./cmd/api

build:
	go build ./cmd/...

fmt:
	gofmt -w cmd internal

.PHONY: test test-cover test-integration

test:
	go test ./...

# Set TEST_DATABASE_URL to a PostgreSQL database where the test user can create schemas.
# Each integration test creates and removes its own schema; public tables are not reset.
test-integration:
	go test ./internal/catalog ./internal/db/postgres ./internal/operations -run Integration -count=1 -v

test-cover:
	go test ./... -coverpkg=./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
