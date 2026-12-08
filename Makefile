.PHONY: build test lint web

build:
	CGO_ENABLED=0 go build -o bin/anomalyd ./cmd/anomalyd

test:
	go test ./...

lint:
	go vet ./...

web:
	bun run --cwd web --bun build
