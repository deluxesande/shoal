# Architecture and milestones

The [README](../README.md#detect-anomalies-in-a-live-caddy-log) explains how to run live detection. Live mode follows one `caddy_file` source with the `http` profile. The detector scores request rates in one-second bins and can save gated anomalies in SQLite. If a webhook is configured, live mode queues newly saved anomalies for best-effort delivery and records outcomes. The local REST API reads saved anomalies; it runs separately from the live follower.

The planned multi-source design gives each `(source_id, profile)` stream its own binning, feature extraction, and statistical baseline. The optional SNN would consume baseline residuals, not source records.

The production target is one Go binary with static dashboard assets. Python is for offline training only. Shoal detects and reports; it does not inspect raw packets or block traffic.

| Milestone | Work |
| --- | --- |
| M0 | Deterministic replay for Caddy logs and a synthetic flow fixture |
| M1 | End-to-end statistical detector, evidence storage, and webhook delivery |
| M2 | Offline SNN training, optional Go inference, and comparison with the baseline |
| M3 | Dashboard, REST/SSE, and static asset embedding |
| M4 | Container, release packaging, and published benchmarks |

M0 is complete: the CLI can replay Caddy logs and synthetic flow JSONL. Flow replay uses a fixed field mapping and prints per-second totals; it does not collect live records, read mappings from YAML, or score flow anomalies. The synthetic flow fixture checks replay correctness, not detection accuracy.

M1's core pipeline is implemented for a single Caddy source. `make test-live test-live-webhook` exercises live detection, SQLite evidence, and successful and failed webhook delivery on Linux. M3 already has a local REST endpoint and a read-only dashboard; SSE and asset embedding are not implemented.
