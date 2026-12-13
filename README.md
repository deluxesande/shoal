# Shoal

**Find unusual traffic in your Caddy access logs.** Shoal is an open-source detector for operators who want to know when request volume suddenly rises or drops. It runs on your machine, learns what normal traffic looks like, and shows the request counts and scores behind each alert. You can inspect the evidence locally or send it to a webhook.

Shoal reads Caddy JSON access logs. It does not inspect packets, block requests, or send raw access logs to the webhook.

## Install

Download the binary for your machine from the [v1.0.0 release](https://github.com/deluxesande/shoal/releases/tag/v1.0.0). Running it does not require Go, Python, or Bun.

| Platform | Intel/AMD (x86-64) | ARM64 |
| --- | --- | --- |
| Linux | `anomalyd-linux-amd64` | `anomalyd-linux-arm64` |
| macOS | `anomalyd-darwin-amd64` | `anomalyd-darwin-arm64` (Apple silicon) |
| Windows | `anomalyd-windows-amd64.exe` | `anomalyd-windows-arm64.exe` |

The Linux x86-64 build has been tested on its target platform. The other binaries are cross-compiled; native runtime testing is not complete.

### Linux and macOS

Set `asset` to the filename from the table, then run:

```sh
release=https://github.com/deluxesande/shoal/releases/download/v1.0.0
asset=anomalyd-linux-amd64
curl -fLO "$release/$asset" && curl -fLO "$release/SHA256SUMS"

verify() {
  if [ "$(uname -s)" = Darwin ]; then
    shasum -a 256 -c
  else
    sha256sum -c
  fi
}

grep -F "  $asset" SHA256SUMS | verify &&
  mkdir -p "$HOME/.local/bin" &&
  install -m 755 "$asset" "$HOME/.local/bin/anomalyd"
```

Make sure `~/.local/bin` is on your `PATH`, or run `~/.local/bin/anomalyd` directly. The macOS binaries are not notarized.

### Windows PowerShell

Set `$asset` to the `.exe` for your machine. This verifies the download and saves it as `anomalyd.exe` in the current directory:

```powershell
$release = 'https://github.com/deluxesande/shoal/releases/download/v1.0.0'
$asset = 'anomalyd-windows-amd64.exe'
Invoke-WebRequest "$release/$asset" -OutFile $asset -ErrorAction Stop
Invoke-WebRequest "$release/SHA256SUMS" -OutFile SHA256SUMS -ErrorAction Stop
$entry = Get-Content SHA256SUMS | Where-Object { $_.EndsWith("  $asset") }
if (-not $entry -or (Get-FileHash $asset -Algorithm SHA256).Hash -ine ($entry -split '\s+')[0]) {
    throw 'SHA-256 verification failed'
}
Copy-Item $asset anomalyd.exe
```

Use `.\anomalyd.exe` in place of `anomalyd` in the examples below. For the Caddy config, use an absolute Windows log path such as `C:/logs/caddy/access.log`.

To build from source on any of these platforms, clone this repository and run `go build ./cmd/anomalyd` with Go 1.25 or newer.

## Detect anomalies in a live Caddy log

Enable JSON access logging in Caddy. Save the following as `caddy.yaml` and set `path` to an existing log file Shoal can read:

```yaml
sources:
  - id: edge
    type: caddy_file
    path: /var/log/caddy/access.log
    profile: http
```

```sh
anomalyd --check-config caddy.yaml
anomalyd --follow-config caddy.yaml --db shoal.db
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

With `--db`, Shoal stores anomaly evidence in SQLite, not raw access logs. Leave off `--db` if you only want terminal output. To send a notification, add `webhook_url` to the source entry and keep `--db`.

```text
Live anomaly
  ├─ Prints evidence in the terminal
  └─ Saves evidence to SQLite with --db
       └─ Sends a webhook if configured
```

```sh
anomalyd --db shoal.db --list-anomalies
```

This lists up to 20 recent anomalies, including their qualifying seconds, request counts, scores, and any recorded webhook outcome. Webhooks are best-effort: there are no retries or recovery of queued deliveries after restart. See the [Caddy config and webhook status reference](examples/caddy/README.md).

## Try Caddy replay

Try Shoal without a running Caddy instance using the example log:

```sh
curl -fLo caddy-demo.jsonl https://raw.githubusercontent.com/deluxesande/shoal/v1.0.0/testdata/replay/caddy.jsonl
anomalyd --replay caddy-demo.jsonl --warmup=10s --db replay.db --source-id caddy-demo
anomalyd --db replay.db --list-anomalies
```

In Windows PowerShell, use `curl.exe` for the download and `.\anomalyd.exe` for the commands. The short warmup is for this fixture. You’ll see two anomalies with evidence for each qualifying second. Replay never sends webhooks. To replay flow logs instead, use [`--replay-format=flow`](examples/netflow/README.md) to get per-second flow, byte, and packet totals without anomaly scoring.

## View results in a browser

Run the read-only API against an existing database from live detection or replay:

```sh
anomalyd --db replay.db --serve
```

The API listens on loopback at [`http://127.0.0.1:8080/api/events`](http://127.0.0.1:8080/api/events). To use the optional dashboard, clone this repository and run `bun install --cwd web --frozen-lockfile` followed by `bun run --cwd web --bun dev` with Bun 1.4 or newer. Open the local URL printed by the dashboard server while the API is running.

[Architecture notes](docs/architecture.md) · [Contributing](CONTRIBUTING.md) · [Apache-2.0 license](LICENSE)
