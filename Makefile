.PHONY: run build tidy docker-up docker-down docker-build migrate-up migrate-down test lint

APP_NAME=blog-api
MAIN_PATH=./cmd/main.go
BINARY=./bin/$(APP_NAME)

## run: Run the application locally
run:
	go run $(MAIN_PATH)

## build: Build the binary
build:
	@mkdir -p bin
	go build -ldflags="-w -s" -o $(BINARY) $(MAIN_PATH)

## tidy: Tidy and vendor dependencies
tidy:
	go mod tidy

## test: Run all tests
test:
	go test -v -race -cover ./...

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## docker-build: Build Docker image
docker-build:
	docker build -t $(APP_NAME):latest .

## docker-up: Start all Docker services
docker-up:
	docker compose up -d

## docker-down: Stop all Docker services
docker-down:
	docker compose down

## docker-logs: Tail application logs
docker-logs:
	docker compose logs -f app

## migrate-up: Apply SQL migration manually via psql
migrate-up:
	psql "$$DATABASE_URL" -f migrations/000001_init_schema.up.sql

## migrate-down: Rollback SQL migration manually via psql
migrate-down:
	psql "$$DATABASE_URL" -f migrations/000001_init_schema.down.sql

## help: Show this help
help:
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
