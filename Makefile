APP_NAME=shareTrip
CMD_DIR=./cmd/shareTrip
PKG=./...
MAIN_FILE=./cmd/shareTrip/main.go

# Для миграций
MIGRATIONS_DIR=./migrations
DATABASE_URL=postgres://postgres:password@localhost:5439/trip?sslmode=disable

.PHONY: deps fmt lint test build run up down migrate-up migrate-down migrate-status check ready

deps:
	go mod tidy
	go mod download

fmt:
	go fmt $(PKG)

lint:
	golangci-lint run

test:
	go test -v $(PKG)

build:
	go build -o bin/$(APP_NAME) $(CMD_DIR)

run:
	go run $(MAIN_FILE)

up:
	docker compose up -d

down:
	docker compose down

migrate-up:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down

migrate-status:
	goose -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" status

check: fmt lint test

ready:
	curl --fail --silent --show-error http://localhost:8080/api/ready
