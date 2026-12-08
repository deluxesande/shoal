# Replay fixtures

`caddy.jsonl` contains 240 synthetic Caddy access records across about four minutes, plus one deliberately truncated line. Each valid line represents one completed HTTP request. `ts` is Unix time in seconds, `request.client_ip` is the client address, `status` is the response code, and `size` is the response byte count. All IP addresses are reserved for documentation.

The first line is a successful `GET /docs?lang=en`; the parser test reads that line and checks that the query is dropped. The rest includes page loads, CSS and JavaScript fetches, cache hits, health checks, and occasional missing resources. A `404` or zero-byte response is still a valid record. Only the truncated line should be skipped.

```sh
go run ./cmd/anomalyd --replay testdata/replay/caddy.jsonl
# 240 accepted, 1 skipped
```

Only commit fixtures that are safe to redistribute. Do not commit private captures, credentials, cookies, or unredacted access logs.
