# Architecture and milestones

See the [README](../README.md) for setup and current behavior. The planned multi-source design gives each `(source_id, profile)` stream its own binning, feature extraction, and baseline. Optional SNN inference would consume baseline residuals, not source records.

| Milestone | Work |
| --- | --- |
| M0 | Deterministic Caddy and flow replay (complete) |
| M1 | Statistical detector, SQLite evidence, and webhooks for one Caddy source (complete) |
| M2 | Offline dataset preparation, snnTorch training, per-profile weight export, optional Go inference, and baseline comparison. [`training/`](../training/) has no training code or dependencies yet. |
| M3 | The Go binary serves the read-only templ dashboard, embedded Tailwind CSS, and JSON API. SSE remains. |
| M4 | Container, release packaging, and published benchmarks |

On Linux, `just test-live --webhook` checks live detection, SQLite evidence, and both successful and failed deliveries.
