# Shoal

Shoal detects unusual request rates in live or recorded Caddy JSON access logs. It can save anomaly evidence in SQLite and notify a webhook when it detects a live anomaly. It also replays flow logs to summarize traffic by second, but does not score flow anomalies.

## Build Shoal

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
| `internal/` | Source configuration, ingestion, binning, detection, SQLite storage, webhook delivery, and the local API |
| `web/` | Read-only SvelteKit dashboard for saved anomalies |
| `training/` | Offline Python workspace |
| `examples/` | Reference source configuration |
| `testdata/replay/` | Synthetic Caddy and flow replay fixtures |
| `docs/` | [Architecture and milestone order](docs/architecture.md) |

Use [`examples/caddy/source.yaml`](examples/caddy/source.yaml) for live detection. [`shoal.example.yaml`](shoal.example.yaml) sketches future settings and is not a valid runtime config.

## Architecture

```mermaid
flowchart LR
    Live[Caddy access log] --> Follow[Follow new lines]
    Caddy[Caddy JSONL] --> Replay[Replay]
    Follow --> HTTP[One-second HTTP bins]
    Replay --> HTTP
    HTTP --> Baseline[Request-rate baseline]
    Baseline --> Gate[Anomaly gate]
    Gate --> Output[Print anomaly evidence]
    Gate -->|With --db| Store[SQLite anomaly evidence]
    Store -->|Live only, if configured| Webhook[Webhook]
    Store --> API[Local REST endpoint]
    API --> UI[Read-only dashboard]
    Flows[Flow JSONL] --> FlowReplay[Replay and total flows by second]
```

The Caddy detector computes `request_rate` and `error_4xx_ratio`, but only scores `request_rate`. Empty HTTP windows have a request rate of zero and an undefined `error_4xx_ratio` (`n/a`).

## Detect anomalies in a live Caddy log

Enable JSON access logging in Caddy and make sure the existing log file is readable by Shoal. From the repository root:

```sh
cp examples/caddy/source.yaml caddy.local.yaml
# Edit caddy.local.yaml to point to your Caddy access log.
./bin/anomalyd --check-config caddy.local.yaml
./bin/anomalyd --follow-config caddy.local.yaml --db shoal.db
```

The config accepts exactly one `caddy_file` source with the `http` profile. `--check-config` validates the settings without opening the log or contacting a webhook. Live mode starts at the end of the existing file, follows rename-and-create rotation, and does not support in-place truncation (`copytruncate`). Stop a foreground run with Ctrl-C. Live follow mode also handles `SIGTERM` from service managers.

Warmup defaults to 24 hours from the first observed bin. The detector flags the second consecutive ready bin with `|z| ≥ 4`, subject to a 15-minute cooldown. Omit `--db` to print evidence without saving it; SQLite stores anomaly evidence, not raw logs.

To enable webhook delivery, add `webhook_url` to the source entry and keep `--db`. Delivery is best-effort: there are no retries or restart recovery. Use `--db shoal.db --list-anomalies` to read saved evidence and any recorded delivery outcome. See the [Caddy source example](examples/caddy/README.md) for the YAML and status meanings.

## Try Caddy replay

```sh
go run ./cmd/anomalyd --replay testdata/replay/caddy.jsonl
```

Replay prints per-second HTTP features and the request-rate z-score, followed by `2018 accepted, 1 skipped` for the shared fixture. Warmup defaults to 24 hours of replay time. Add `--warmup=10s` to see two `would_alert=true` decisions, each followed by a JSON record with the request rate and z-score for both qualifying bins. A flag needs two consecutive ready bins with `|z| ≥ 4` and is subject to a 15-minute cooldown. See the [fixture timeline](testdata/replay/README.md) for the suppressed streaks. No alerts are sent.

## Try flow replay

```sh
go run ./cmd/anomalyd --replay-format=flow --replay testdata/replay/flow.jsonl
```

Flow replay prints the flow count, bytes, and packets for each second, including seconds with no records. It uses a [fixed JSON field mapping](examples/netflow/README.md), does not score anomalies, and does not support `--db`. See the [fixture and expected output](testdata/replay/README.md#flow-fixture).

## Try the local dashboard

The server and dashboard can also read a database populated by live detection. To try them with demo data, use the replay steps below.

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
