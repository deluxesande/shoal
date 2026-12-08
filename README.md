# Shoal

Shoal is an open-source project for detecting anomalies in structured logs and flow records at small network edges. This repository contains the first ingestion building block, not a working detector.

## Build the starter

Requires Go 1.24+ and, for the static web placeholder, Node.js 22.17+ (22.x) or 24+ with npm. Python 3.12+ is reserved for offline training and is not needed for either build.

```sh
make build test lint
npm --prefix web ci
npm --prefix web run check
make web
```

The Go build creates `bin/anomalyd`. Running it exits without starting a service. The web build creates `web/build/index.html`; use `npm --prefix web run dev` to preview locally. The web assets are not embedded in the Go stub yet.

## Layout

| Path | Role |
| --- | --- |
| `cmd/anomalyd/` | Go entry point |
| `internal/` | Event type, Caddy parser, and file replay; reserved packages for features, detection, storage, alerts, and the API |
| `web/` | Static SvelteKit and TypeScript placeholder |
| `training/` | Offline Python workspace |
| `examples/` | Reference source configuration |
| `testdata/replay/` | Synthetic Caddy fixture and future replay data |
| `docs/` | [Architecture and milestone order](docs/architecture.md) |

`shoal.example.yaml` illustrates the proposed configuration. The binary does not load it.

**M0: deterministic replay** has started. The Caddy parser normalizes JSON access logs, and the replay command reports how many records it accepted or skipped:

```sh
go run ./cmd/anomalyd --replay testdata/replay/caddy.jsonl
```

Replay currently covers Caddy only. It does not score or store events, send alerts, or serve the dashboard.

Licensed under [Apache-2.0](LICENSE). Contributions require [DCO sign-off](CONTRIBUTING.md).
