# Replay fixtures

`caddy.jsonl` contains 2,018 synthetic Caddy access records across about 15 minutes, plus one deliberately truncated line. Each valid line represents one completed HTTP request. All IP addresses are reserved for documentation. The first line is unchanged: the parser test uses it to check that `/docs?lang=en` becomes `/docs`.

```sh
go run ./cmd/anomalyd --replay testdata/replay/caddy.jsonl --warmup=10s
# 2018 accepted, 1 skipped
```

| Time (UTC) | What to look for |
| --- | --- |
| `02:20:13`–`02:20:14` | The `404` is accepted; the following empty second has `request_rate=0.00/s` and `error_4xx_ratio=n/a`. |
| `02:20:16`–`02:20:17` | Two high scores during warmup do not flag. |
| `02:20:27` | One high score followed by normal traffic does not flag. |
| `02:20:30`–`02:20:32` | The second of three high bins flags once, at `02:20:31`. |
| `02:21:31`–`02:21:32` | A fresh streak during cooldown is suppressed. |
| `02:35:29`–`02:35:31` | A streak qualifies just before cooldown ends and stays suppressed at expiry. |
| `02:35:32`–`02:35:34` | A normal bin resets the streak; the second high bin of the new streak flags at `02:35:34`. |

With `--warmup=10s`, the two JSON anomaly records show the bins `02:20:30` → `02:20:31` and `02:35:33` → `02:35:34`. Pipe replay through `grep '^{'` to print only those records. With the default 24-hour warmup, neither flag fires. This fixture checks replay behavior; it is not a detection benchmark.

## Flow fixture

`flow.jsonl` contains three synthetic flow records and one deliberately truncated line. Two records share the first second, so that bin counts both flows and sums their bytes and packets. The truncated line between them is skipped. The next second contains no records, so replay prints a zero bin. The last record's bin is printed at end-of-file.

```sh
go run ./cmd/anomalyd --replay-format=flow --replay testdata/replay/flow.jsonl
```

```text
2026-01-01T00:00:00Z: 2 flows, 150 bytes, 3 packets
2026-01-01T00:00:01Z: 0 flows, 0 bytes, 0 packets
2026-01-01T00:00:02Z: 1 flows, 30 bytes, 1 packets
3 accepted, 1 skipped
```

Only commit fixtures that are safe to redistribute. Do not commit private captures, credentials, cookies, or unredacted access logs.
