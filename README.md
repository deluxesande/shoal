# Shoal

**Find sudden spikes and drops in Caddy traffic.** Shoal runs locally, learns your normal request rate from JSON access logs, and shows the evidence behind each alert. It does not inspect packets or block requests.

## Install

### Linux and macOS (x86-64 and ARM64)

```sh
curl -fsSLo install.sh https://raw.githubusercontent.com/deluxesande/shoal/main/scripts/install.sh && sh ./install.sh
```

### Windows PowerShell (x86-64 and ARM64)

```powershell
Invoke-WebRequest -UseBasicParsing https://raw.githubusercontent.com/deluxesande/shoal/main/scripts/install.ps1 -OutFile install.ps1; if ($?) { .\install.ps1 }
```

The installer picks the right binary, verifies its SHA-256 checksum, and saves it in the current folder. No admin access or `PATH` changes. You can review the [shell](scripts/install.sh) or [PowerShell](scripts/install.ps1) script first, or get the binary directly from the [v1.1.0 release](https://github.com/deluxesande/shoal/releases/tag/v1.1.0). See the [v1.1.0 changelog](docs/releases/v1.1.0.md).

Linux x86-64 was tested natively; the other binaries are cross-compiled and have not completed native runtime testing. macOS binaries are not notarized. On Windows, use `.\anomalyd.exe` and `curl.exe` in the examples below.

## Detect anomalies in a live Caddy log

Enable JSON access logging in Caddy. Save the [example source](https://raw.githubusercontent.com/deluxesande/shoal/v1.1.0/examples/caddy/source.yaml) as `caddy.yaml`. Point `path` to your existing log (on Windows, for example, `C:/logs/caddy/access.log`) and keep `id` stable if the log moves.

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
curl -fLo caddy-demo.jsonl https://raw.githubusercontent.com/deluxesande/shoal/v1.1.0/testdata/replay/caddy.jsonl
./anomalyd --replay caddy-demo.jsonl --warmup=10s --db replay.db --source-id caddy-demo
./anomalyd --db replay.db --list-anomalies
```

The short warmup lets this fixture produce two anomalies. See the [fixture guide](testdata/replay/README.md) for expected results and the flow replay format.

## View results in a browser

Run the read-only dashboard against an existing database from live detection or replay:

```sh
./anomalyd --db replay.db --serve
```

Open [`http://127.0.0.1:8080/`](http://127.0.0.1:8080/) to inspect recent anomalies and their qualifying bins. The dashboard and [`GET /api/events`](http://127.0.0.1:8080/api/events) are served by the same binary on loopback. No separate frontend server is needed.

From a source checkout, use these local development shortcuts:

| Command | What it does |
| --- | --- |
| `just dev` (or `just demo`) | Replays the bundled Caddy fixture into a temporary database, then serves the dashboard. No Caddy instance is needed. |
| `just serve replay.db` | Serves the dashboard and API from an existing database. |
| `just follow caddy.yaml` | Follows the configured live Caddy log and saves anomalies to `shoal.db`. Pass a second argument to choose a different database. |

Each shortcut builds Shoal first. Open `http://127.0.0.1:8080/` after `just dev` or `just serve`, and press Ctrl-C to stop it. No Tailwind CLI is needed unless you're regenerating dashboard styles.

[Architecture notes](docs/architecture.md) · [Contributing](CONTRIBUTING.md) · [Apache-2.0 license](LICENSE)
