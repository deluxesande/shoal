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
| `internal/` | Event type, Caddy parser, replay, HTTP features, baseline scoring, and SQLite storage; reserved packages for alerts and the API |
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
    Bins --> HTTP[HTTP features]
    HTTP --> Baseline[Request-rate baseline]
    Baseline --> Gate[Dry-run alert gate]
    Gate --> Output[Print features, score, and decision]
    Baseline -. Residuals .-> SNN[Optional Tier 2 SNN]
    SNN -.-> Gate
    Gate -->|Optional| Store[SQLite anomaly evidence]
    Store -.-> Alerts[Webhook and ntfy]
    Store --> API[Local REST endpoint]
    API -.-> UI[Dashboard and live updates]
```

Solid arrows run today. Replay computes `request_rate` and `error_4xx_ratio`, but only scores `request_rate`. Empty windows contribute a rate of zero and an undefined `error_4xx_ratio` (`n/a`). Generic JSON and flow replay are still pending.

### Try Caddy replay

```sh
go run ./cmd/anomalyd --replay testdata/replay/caddy.jsonl
```

Replay prints per-second HTTP features and the request-rate z-score, followed by `2018 accepted, 1 skipped` for the shared fixture. Warmup defaults to 24 hours of replay time. Add `--warmup=10s` to see two `would_alert=true` decisions, each followed by a JSON record with the request rate and z-score for both qualifying bins. A flag needs two consecutive ready bins with `|z| ≥ 4` and is subject to a 15-minute cooldown. See the [fixture timeline](testdata/replay/README.md) for the suppressed streaks. No alerts are sent.

To save anomaly evidence locally, pass `--db` and a stable `--source-id`:

```sh
go run ./cmd/anomalyd --replay testdata/replay/caddy.jsonl --warmup=10s \
  --db replay.db --source-id caddy-demo
sqlite3 replay.db 'SELECT COUNT(*) FROM anomalies;'
```

On a fresh database, the count is `2`. Replaying with the same source ID leaves it at `2`. Only anomaly evidence is stored, not raw access logs.

To inspect the 20 most recent anomalies without running replay or modifying the database:

```sh
go run ./cmd/anomalyd --db replay.db --list-anomalies
```

To serve the same results as a JSON array, start the read-only server in one terminal and query it from another:

```sh
go run ./cmd/anomalyd --db replay.db --serve
```

```sh
curl -fsS http://127.0.0.1:8080/api/events
```

The server binds to IPv4 loopback only. It does not run replay, write to SQLite, or serve the dashboard.

Licensed under [Apache-2.0](LICENSE). Contributions require [DCO sign-off](CONTRIBUTING.md).
