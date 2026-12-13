# Caddy source

[`source.yaml`](source.yaml) is a working config for one Caddy JSON access log. Set `path` to the existing log file and keep `id` stable if the file moves. Follow the [live quickstart](../../README.md#detect-anomalies-in-a-live-caddy-log) to validate and run it. To score an existing file from the beginning, use [Caddy replay](../../README.md#try-caddy-replay) instead.

## Optional webhook

Add `webhook_url` under the source entry:

```yaml
sources:
  - id: edge
    type: caddy_file
    path: /var/log/caddy/access.log
    profile: http
    webhook_url: https://hooks.example.com/shoal
```

With a webhook configured, `--follow-config` requires `--db`. Shoal saves each new anomaly before attempting an HTTP POST containing `source_id` and `anomaly`. The request has a five-second timeout and does not follow redirects. Keep the config private if the URL contains a secret.

| `webhook_status` | Meaning |
| --- | --- |
| `delivered` | The endpoint returned a 2xx response. |
| `failed` | The request failed or the endpoint returned a non-2xx response. |
| `skipped` | The delivery queue was full; the evidence was still saved. |

An absent status means no outcome was recorded. This includes anomalies saved without a webhook and queued deliveries interrupted by shutdown. Shoal does not retry, recover queued deliveries after restart, or send webhooks for replayed anomalies.
