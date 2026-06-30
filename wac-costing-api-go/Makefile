.PHONY: build run tidy migrate

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

tidy:
	go mod tidy

test:
	go test ./...
