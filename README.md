# Shoal

Shoal is an open-source project for detecting anomalies in structured logs and flow records at small network edges. This repository contains the first ingestion building block, not a working detector.

## Build the starter

Requires Go 1.24+ and, for the static web placeholder, Bun 1.4+. Python 3.12+ is reserved for offline training and is not needed for either build.

```sh
make build test lint
bun install --cwd web --frozen-lockfile
bun run --cwd web --bun check
make web
```

The Go build creates `bin/anomalyd`, currently a replay CLI. The web build creates `web/build/index.html`; use `bun run --cwd web --bun dev` to preview locally. The web assets are not embedded in the Go binary yet.

## Layout

| Path | Role |
| --- | --- |
| `cmd/anomalyd/` | Go entry point |
| `internal/` | Event type, Caddy parser, file replay, and request binning; reserved packages for detection, storage, alerts, and the API |
| `web/` | Static SvelteKit and TypeScript placeholder |
| `training/` | Offline Python workspace |
| `examples/` | Reference source configuration |
| `testdata/replay/` | Synthetic Caddy fixture and future replay data |
| `docs/` | [Architecture and milestone order](docs/architecture.md) |

`shoal.example.yaml` illustrates the proposed configuration. The binary does not load it.

## Architecture

```mermaid
flowchart LR
    Logs[Caddy JSONL] --> Replay[Replay and normalize]
    Replay --> Bins[One-second request bins]
    Bins --> Output[Print counts]
    Bins -. Next .-> HTTP[HTTP feature vector]
    HTTP -.-> Baseline[Tier 1 statistical baseline]
    Baseline -.-> Gate[Alert gate]
    Baseline -. Residuals .-> SNN[Optional Tier 2 SNN]
    SNN -.-> Gate
    Gate -.-> Store[SQLite evidence and delivery state]
    Store -.-> Alerts[Webhook and ntfy]
    Store -.-> UI[REST, SSE, and dashboard]
```

Solid arrows run today. Dashed arrows show planned work. **Next:** pass the full event into the binner and emit `request_rate` and `error_4xx_ratio` before adding baseline scoring. Generic JSON and flow replay are still pending.

### Try Caddy replay

```sh
go run ./cmd/anomalyd --replay testdata/replay/caddy.jsonl
```

Replay prints per-second request counts followed by `240 accepted, 1 skipped` for the shared fixture.

Licensed under [Apache-2.0](LICENSE). Contributions require [DCO sign-off](CONTRIBUTING.md).
