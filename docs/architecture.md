# Architecture and milestones

See the [README](../README.md) for setup and current behavior. The planned multi-source design gives each `(source_id, profile)` stream its own binning, feature extraction, and baseline. Optional SNN inference would consume baseline residuals, not source records.

| Milestone | Work |
| --- | --- |
| M0 | Deterministic Caddy and flow replay (complete) |
| M1 | Statistical detector, SQLite evidence, and webhooks for one Caddy source (complete) |
| M2 | Offline dataset preparation, snnTorch training, per-profile weight export, optional Go inference, and baseline comparison. [`training/`](../training/) has no training code or dependencies yet. |
| M3 | REST and read-only dashboard exist; SSE and embedding the dashboard in the Go binary remain. |
| M4 | Container, release packaging, and published benchmarks |

On Linux, `make test-live test-live-webhook` checks live detection, SQLite evidence, and both successful and failed deliveries.
