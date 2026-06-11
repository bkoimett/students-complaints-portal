.PHONY: run build test docker-up docker-down seed lint

## run: start the server locally (requires .env and running Postgres)
run:
	go run ./cmd/server

## build: compile production binary
build:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/server ./cmd/server

## test: run all tests
test:
	go test ./... -v -race -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

## docker-up: start full stack with docker compose
docker-up:
	docker compose up --build -d
	@echo "API:      http://localhost:8080"
	@echo "Adminer:  http://localhost:8081"

## docker-down: stop all containers
docker-down:
	docker compose down

## docker-logs: follow API logs
docker-logs:
	docker compose logs -f api

## lint: run golangci-lint
lint:
	golangci-lint run ./...

## tidy: tidy go modules
tidy:
	go mod tidy

## reset-db: drop and recreate database (destructive!)
reset-db:
	docker compose exec db psql -U postgres -c "DROP DATABASE IF EXISTS complaints_portal;"
	docker compose exec db psql -U postgres -c "CREATE DATABASE complaints_portal;"
	@echo "Database reset. Restart API to re-run migrations and seed."
