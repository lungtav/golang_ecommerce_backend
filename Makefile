ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: help run build test test-race cover fmt vet sqlc migrate-up migrate-down migrate-status docker-up docker-down

help:
	@echo "run            start the API on :8080"
	@echo "build          compile the API into bin/api"
	@echo "test           run the test suite"
	@echo "test-race      run tests with the race detector"
	@echo "cover          run tests and print coverage"
	@echo "fmt            format Go source"
	@echo "vet            run go vet"
	@echo "sqlc           regenerate database code from sql/queries"
	@echo "migrate-up     apply goose migrations"
	@echo "migrate-down   roll back the last goose migration"
	@echo "migrate-status show goose migration status"
	@echo "docker-up      run postgres, migrations and the API in Docker"
	@echo "docker-down    stop the Docker stack and remove volumes"

run:
	go run ./cmd

build:
	go build -o bin/api ./cmd

test:
	go test ./...

test-race:
	go test -race ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

fmt:
	gofmt -w cmd internals

vet:
	go vet ./...

sqlc:
	sqlc generate

migrate-up:
	goose -dir sql/migrations up

migrate-down:
	goose -dir sql/migrations down

migrate-status:
	goose -dir sql/migrations status

docker-up:
	docker compose up --build

docker-down:
	docker compose down -v
