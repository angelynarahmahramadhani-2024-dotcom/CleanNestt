.PHONY: run run-pg build test vet tidy migrate-up migrate-down docker-up docker-down docker-logs

APP_NAME=cleannest
DB_NAME?=cleannest_db
DB_USER?=postgres

run:
	go run ./cmd

run-pg:
	USE_SQL_DB=true go run ./cmd

build:
	go build -o bin/$(APP_NAME) ./cmd

test:
	go test -v ./...

vet:
	go vet ./...

tidy:
	go mod tidy

migrate-up:
	psql -U $(DB_USER) -d $(DB_NAME) -f migrations/000001_init_schema.up.sql
	psql -U $(DB_USER) -d $(DB_NAME) -f migrations/000002_seed_data.up.sql

migrate-down:
	psql -U $(DB_USER) -d $(DB_NAME) -f migrations/000002_seed_data.down.sql
	psql -U $(DB_USER) -d $(DB_NAME) -f migrations/000001_init_schema.down.sql

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f
