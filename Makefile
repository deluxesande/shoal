.PHONY: build test test-live test-live-webhook lint web

build:
	CGO_ENABLED=0 go build -o bin/anomalyd ./cmd/anomalyd

test:
	go test ./...

test-live:
	python3 scripts/test-live-follow.py

test-live-webhook:
	python3 scripts/test-live-follow.py --webhook

lint:
	go vet ./...

web:
	bun run --cwd web --bun build
