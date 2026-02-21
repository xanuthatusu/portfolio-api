.PHONY: run-api run-worker migrate-up migrate-down migrate-status test lint build

run-api:
	go run ./cmd/api

run-worker:
	go run ./cmd/worker

migrate-up:
	go run ./cmd/migrate -command up

migrate-down:
	go run ./cmd/migrate -command down

migrate-status:
	go run ./cmd/migrate -command status

build:
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker
	go build -o bin/migrate ./cmd/migrate

test:
	go test ./... -v -race

lint:
	golangci-lint run ./...
