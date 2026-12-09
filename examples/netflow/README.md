# Flow source

Offline flow replay reads JSONL with a fixed set of fields: `time` (RFC3339), `src_addr`, `dst_addr`, `dst_port`, `bytes`, and `packets`. The `lan` entry in [`shoal.example.yaml`](../../shoal.example.yaml) illustrates this mapping, but the CLI does not load it. There is no live collector.

Shoal treats `bytes` as `bytes_out` (responder to initiator). Verify your exporter's convention before replaying exported records. To try the built-in synthetic data, see the [flow fixture](../../testdata/replay/README.md#flow-fixture).
