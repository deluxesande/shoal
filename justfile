set shell := ["bash", "-euo", "pipefail", "-c"]

# List recipes
default:
    @just --list

# --- Test ---

# Go unit tests
test:
    go test ./...

# go vet
lint:
    go vet ./...

# Live Caddy-follow test
test-live:
    python3 scripts/test-live-follow.py

# Live Caddy-follow test including webhook delivery
test-live-webhook:
    python3 scripts/test-live-follow.py --webhook

# Web: install deps, typecheck
web-check:
    bun install --cwd web --frozen-lockfile
    bun run --cwd web --bun check

# Everything CI-ish: Go tests, vet, live tests (with webhook), web check
test-all: test lint test-live test-live-webhook web-check

# --- Build / run ---

# Build bin/anomalyd
build:
    CGO_ENABLED=0 go build -o bin/anomalyd ./cmd/anomalyd

# Build the dashboard into web/build
web:
    bun run --cwd web --bun build

# Dashboard dev server (needs `anomalyd --db replay.db --serve` running)
web-dev:
    bun run --cwd web --bun dev

# --- Stage: build release artifacts into dist/ and verify them ---

# Linux x86-64 binary + SHA256SUMS, same names as the GitHub release
stage:
    rm -rf dist && mkdir dist
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/anomalyd-linux-amd64 ./cmd/anomalyd
    cd dist && sha256sum anomalyd-linux-amd64 > SHA256SUMS && sha256sum -c SHA256SUMS
    dist/anomalyd-linux-amd64 --check-config examples/caddy/source.yaml

# --- Deploy: publish a GitHub release (outward-facing, asks first) ---

# Usage: just deploy v1.0.1  (tests, stages, tags HEAD, pushes the tag, creates the release)
[confirm("Tag HEAD, push the tag, and publish a public GitHub release?")]
deploy version: test lint stage
    @test -z "$(git status --porcelain)" || { echo "working tree not clean"; exit 1; }
    git tag -a {{version}} -m "Shoal {{version}}"
    git push origin {{version}}
    gh release create {{version}} dist/anomalyd-linux-amd64 dist/SHA256SUMS --title "Shoal {{version}}" --generate-notes
