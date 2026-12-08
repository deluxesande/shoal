# Contributing

Shoal uses the [Developer Certificate of Origin](https://developercertificate.org/) (DCO), not a contributor license agreement. Sign off each commit with `git commit -s`.

Run `make test lint` for Go changes. For web changes, run `npm --prefix web ci`, `npm --prefix web run check`, and `make web`. Include a fixture or regression test when adding behavior.
