# Planned architecture

The [README architecture diagram](../README.md#architecture) shows what runs today and what to wire next.

Adapters (`caddy_file`, `generic_json`) emit normalized events. Each `(source_id, profile)` stream owns its binning, feature extraction, and statistical baseline. The optional SNN consumes baseline residuals, not source records. Gated anomalies go to SQLite with evidence and delivery state for alerts and the dashboard.

The production target is one Go binary with static dashboard assets. Python is for offline training only. Shoal detects and reports; it does not inspect raw packets or block traffic.

| Milestone | Work |
| --- | --- |
| M0 | Deterministic replay for Caddy logs and a synthetic flow fixture |
| M1 | End-to-end statistical detector, evidence storage, and webhook delivery |
| M2 | Offline SNN training, optional Go inference, and comparison with the baseline |
| M3 | Dashboard, REST/SSE, and static asset embedding |
| M4 | Container, release packaging, and published benchmarks |

M0 is complete: the CLI can replay Caddy logs and synthetic flow JSONL. Flow replay uses a fixed field mapping and prints per-second totals; it does not collect live records, read mappings from YAML, or score flow anomalies. The synthetic flow fixture checks replay correctness, not detection accuracy.
