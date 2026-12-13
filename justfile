set shell := ["bash", "-euo", "pipefail", "-c"]

[private]
default:
    @just --list --unsorted

# --- Local development ---
# Replay the bundled fixture into a temporary database, then serve the dashboard
[group("dev")]
demo: build
    #!/usr/bin/env bash
    set -euo pipefail
    work=$(mktemp -d "${TMPDIR:-/tmp}/shoal-demo.XXXXXX")
    trap 'rm -rf -- "$work"' EXIT
    trap 'exit 130' INT
    trap 'exit 143' TERM
    bin/anomalyd --replay testdata/replay/caddy.jsonl --warmup=10s --db "$work/demo.db" --source-id caddy-demo > "$work/replay.log"
    bin/anomalyd --db "$work/demo.db" --serve

# Serve the local dashboard and JSON API from an existing database
[group("dev")]
serve db="replay.db": build
    bin/anomalyd --db {{quote(db)}} --serve

# Follow a live Caddy log and save anomalies to SQLite
[group("dev")]
follow config db="shoal.db": build
    bin/anomalyd --follow-config {{quote(config)}} --db {{quote(db)}}

# --- Checks ---

# Go unit tests
[group("checks")]
test:
    go test ./...

# go vet
[group("checks")]
lint:
    go vet ./...

# Live Caddy-follow test (add webhook delivery with `just test-live --webhook`)
[group("checks")]
test-live *args:
    python3 scripts/integration/test-live-follow.py {{args}}

# Go tests, vet, and live tests (with webhook)
[group("checks")]
test-all: test lint test-live (test-live "--webhook")

# --- Build ---

# Build bin/anomalyd
[group("build")]
build:
    CGO_ENABLED=0 go build -o bin/anomalyd ./cmd/anomalyd

# Regenerate the dashboard template and CSS (requires the Tailwind CLI)
[group("build")]
web:
    go generate ./internal/api/dashboard

# --- Release ---

# Build all six release binaries and verify their checksums
[group("release")]
stage:
    sh scripts/release/stage.sh

# Publish staged binaries with the version's changelog (e.g. just deploy v1.1.0)
[confirm("Tag HEAD, push the tag, and publish a public GitHub release?")]
[group("release")]
deploy version: test lint stage
    @test -z "$(git status --porcelain)" || { echo "working tree not clean"; exit 1; }
    @test -s {{quote("docs/releases/" + version + ".md")}} || { echo "release changelog missing"; exit 1; }
    git tag -a {{quote(version)}} -m {{quote("Shoal " + version)}}
    git push origin {{quote("refs/tags/" + version)}}
    gh release create {{quote(version)}} dist/* --verify-tag --title {{quote("Shoal " + version)}} --notes-file {{quote("docs/releases/" + version + ".md")}}
