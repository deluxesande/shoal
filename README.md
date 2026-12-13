# Shoal

**Find sudden spikes and drops in Caddy traffic.** Shoal runs locally, learns your normal request rate from JSON access logs, and shows the evidence behind each alert. It does not inspect packets or block requests.

## Install

Download your binary and `SHA256SUMS` from the [v1.0.0 release](https://github.com/deluxesande/shoal/releases/tag/v1.0.0). The binary needs no Go, Python, or Bun runtime.

| Platform | Intel/AMD (x86-64) | ARM64 |
| --- | --- | --- |
| Linux | `anomalyd-linux-amd64` | `anomalyd-linux-arm64` |
| macOS | `anomalyd-darwin-amd64` | `anomalyd-darwin-arm64` (Apple silicon) |
| Windows | `anomalyd-windows-amd64.exe` | `anomalyd-windows-arm64.exe` |

The Linux x86-64 build has been tested on its target platform. The other binaries are cross-compiled; native runtime testing is not complete.

Before running the binary, compare its hash to the matching entry in `SHA256SUMS`. Replace `FILE` with the downloaded filename:

| Platform | Check the hash |
| --- | --- |
| Linux | `sha256sum FILE` |
| macOS | `shasum -a 256 FILE` |
| Windows PowerShell | `Get-FileHash FILE` |

- **Linux/macOS:** Rename the file to `anomalyd` and run `chmod +x anomalyd`. The macOS binaries are not notarized.
- **Windows:** Rename the file to `anomalyd.exe`. In the examples below, use `.\anomalyd.exe` instead of `./anomalyd` and `curl.exe` instead of `curl`.

To build from source on any of these platforms, clone this repository and run `go build ./cmd/anomalyd` with Go 1.25 or newer.

## Detect anomalies in a live Caddy log

Enable JSON access logging in Caddy. Save the [example source](https://raw.githubusercontent.com/deluxesande/shoal/v1.0.0/examples/caddy/source.yaml) as `caddy.yaml`. Point `path` to your existing log (on Windows, for example, `C:/logs/caddy/access.log`) and keep `id` stable if the log moves.

```sh
./anomalyd --check-config caddy.yaml
./anomalyd --follow-config caddy.yaml --db shoal.db
```

```text
Caddy writes a request
         ↓
Shoal reads the new log line
         ↓
Shoal counts requests per second
```

Shoal follows one Caddy file at a time. It starts at the end of the file, so existing entries are not scored in live mode. It supports rename-and-create log rotation, but not `copytruncate`. Stop with Ctrl-C. On Linux and macOS, the follower also handles `SIGTERM`.

## How Shoal decides what to flag

Each second's request count is compared with a rolling baseline. After a default 24-hour warmup, two consecutive seconds with a z-score of at least 4 in either direction can trigger an anomaly. Alerts are subject to a 15-minute cooldown. Shoal also reports the fraction of requests returning 4xx, but only request rate affects the score.

```text
Example after warmup

Usual traffic          about 2 requests/sec
First unusual second       22 requests     z = +12.0
Next unusual second        24 requests     z =  +9.0
                                            ↓
                                      Anomaly flagged
```

## Inspect evidence or send a webhook

```text
Live anomaly
  ├─ Terminal evidence
  └─ SQLite evidence (--db)
       └─ Optional webhook (webhook_url)
```

Shoal only stores or sends anomaly evidence, not raw logs. To send webhooks, set `webhook_url` to an HTTP(S) endpoint on the Caddy source and use `--db`. Keep the config private if the URL contains a secret.

```sh
./anomalyd --db shoal.db --list-anomalies
```

This lists up to 20 recent anomalies and their recorded webhook outcomes. For each newly saved live anomaly, Shoal can POST `source_id` and `anomaly` as JSON with a five-second timeout and no redirects. The status is `delivered` for 2xx, `failed` for delivery errors or non-2xx, and `skipped` when the queue is full. No status means no outcome was recorded (for example, if shutdown interrupted delivery). Shoal does not retry, recover queued deliveries after restart, or send webhooks in replay mode.

## Try Caddy replay

Try Shoal without a running Caddy instance using the example log:

```sh
curl -fLo caddy-demo.jsonl https://raw.githubusercontent.com/deluxesande/shoal/v1.0.0/testdata/replay/caddy.jsonl
./anomalyd --replay caddy-demo.jsonl --warmup=10s --db replay.db --source-id caddy-demo
./anomalyd --db replay.db --list-anomalies
```

The short warmup lets this fixture produce two anomalies. See the [fixture guide](testdata/replay/README.md) for expected results and the flow replay format.

## View results in a browser

Run the read-only API against an existing database from live detection or replay:

```sh
./anomalyd --db replay.db --serve
```

The API listens on loopback at [`http://127.0.0.1:8080/api/events`](http://127.0.0.1:8080/api/events). To use the optional dashboard, clone this repository and run `bun install --cwd web --frozen-lockfile` followed by `bun run --cwd web --bun dev` with Bun 1.4 or newer. Open the local URL printed by the dashboard server while the API is running.

[Architecture notes](docs/architecture.md) · [Contributing](CONTRIBUTING.md) · [Apache-2.0 license](LICENSE)
