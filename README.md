# Shoal

Shoal is an open-source project for detecting anomalies in structured logs and flow records at small network edges. Shoal can replay Caddy logs to detect request-rate anomalies and replay flow logs to summarize traffic by second.

## Build the starter

Requires Go 1.25+ and, for the web dashboard, Bun 1.4+. Python is not required for either build. Offline training uses Python 3.12+; the optional live integration tests use Python 3 on Linux.

```sh
make build test lint
bun install --cwd web --frozen-lockfile
bun run --cwd web --bun check
make web
```

The Go build creates `bin/anomalyd`. The web build creates `web/build/index.html`. The web assets are not embedded in the Go binary yet.

## Layout

| Path | Role |
| --- | --- |
| `cmd/anomalyd/` | Go entry point |
| `internal/` | Event type, Caddy parser, replay, HTTP features, baseline scoring, and SQLite storage; reserved packages for alerts and the API |
| `web/` | Static SvelteKit and TypeScript placeholder |
| `training/` | Offline Python workspace |
| `examples/` | Reference source configuration |
| `testdata/replay/` | Synthetic Caddy and flow replay fixtures |
| `docs/` | [Architecture and milestone order](docs/architecture.md) |

`shoal.example.yaml` illustrates the proposed configuration. The binary does not load it.

## Architecture

```mermaid
flowchart LR
    Logs[Caddy JSONL] --> Replay[Replay and normalize]
    Flows[Flow JSONL] --> Replay
    Replay --> Bins[One-second bins]
    Bins -->|Flow| Totals[Print flow, byte, and packet totals]
    Bins -->|Caddy| HTTP[HTTP features]
    HTTP --> Baseline[Request-rate baseline]
    Baseline --> Gate[Dry-run alert gate]
    Gate --> Output[Print features, score, and decision]
    Baseline -. Residuals .-> SNN[Optional Tier 2 SNN]
    SNN -.-> Gate
    Gate -->|Optional| Store[SQLite anomaly evidence]
    Store -.-> Alerts[Webhook and ntfy]
    Store --> API[Local REST endpoint]
    API --> UI[Read-only dashboard in development]
    UI -.-> Live[Live updates and embedded assets]
```

Solid arrows run today. Caddy replay computes `request_rate` and `error_4xx_ratio`, but only scores `request_rate`. Empty HTTP windows contribute a rate of zero and an undefined `error_4xx_ratio` (`n/a`).

### Try Caddy replay

```sh
go run ./cmd/anomalyd --replay testdata/replay/caddy.jsonl
```

Replay prints per-second HTTP features and the request-rate z-score, followed by `2018 accepted, 1 skipped` for the shared fixture. Warmup defaults to 24 hours of replay time. Add `--warmup=10s` to see two `would_alert=true` decisions, each followed by a JSON record with the request rate and z-score for both qualifying bins. A flag needs two consecutive ready bins with `|z| ≥ 4` and is subject to a 15-minute cooldown. See the [fixture timeline](testdata/replay/README.md) for the suppressed streaks. No alerts are sent.

### Try flow replay

```sh
go run ./cmd/anomalyd --replay-format=flow --replay testdata/replay/flow.jsonl
```

Flow replay prints the flow count, bytes, and packets for each second, including seconds with no records. It uses a [fixed JSON field mapping](examples/netflow/README.md), does not score anomalies, and does not support `--db`. See the [fixture and expected output](testdata/replay/README.md#flow-fixture).

### Populate the dashboard demo database

From the repository root, run this before starting `--serve` or opening the dashboard:

```sh
go run ./cmd/anomalyd --replay testdata/replay/caddy.jsonl \
  --warmup=10s --db replay.db --source-id caddy-demo
```

This creates `replay.db` and saves two demo anomalies. The default 24-hour warmup is longer than the fixture, so keep `--warmup=10s` for this demo. Replaying with the same source ID does not duplicate the records. Only anomaly evidence is stored, not raw access logs.

To inspect the 20 most recent anomalies without running replay or modifying the database:

```sh
go run ./cmd/anomalyd --db replay.db --list-anomalies
```

Once `replay.db` exists, start the read-only server in one terminal and query it from another. Use the same database path as in the replay command: `--serve` does not create a missing database.

```sh
go run ./cmd/anomalyd --db replay.db --serve
```

```sh
curl -fsS http://127.0.0.1:8080/api/events
```

The server binds to IPv4 loopback only. It does not run replay, write to SQLite, or serve the dashboard assets.

With the Go server still running, start the Svelte dashboard in another terminal:

```sh
bun run --cwd web --bun dev
```

The dev server prints its local URL (usually `http://127.0.0.1:5173`). It proxies `/api/events` to Go so the dashboard can show saved anomalies and their qualifying bins without enabling CORS. The static build needs a host that also routes `/api/events`; it is not a standalone dashboard yet.

Licensed under [Apache-2.0](LICENSE). Contributions require [DCO sign-off](CONTRIBUTING.md).
