# Contributing

Shoal uses the [Developer Certificate of Origin](https://developercertificate.org/) (DCO), not a contributor license agreement. Sign off each commit with `git commit -s`.

Run `just test lint` for Go changes. For web changes, run `bun install --cwd web --frozen-lockfile`, `bun run --cwd web --bun check`, and `just web`. Include a fixture or regression test when adding behavior.
