APP_NAME := dianzhu-api

.PHONY: run tidy build test fmt lint check migrate-up seed

run:
	go run ./cmd/api

tidy:
	go mod tidy

build:
	go build -o ./build/$(APP_NAME).exe ./cmd/api

test:
	go test ./...

fmt:
	go fmt ./...

lint:
	go vet ./...

check:
	go fmt ./...
	go vet ./...
	go test ./...
	go build ./cmd/api

migrate-up:
	go run ./cmd/migrate up

seed:
	go run ./cmd/seed
