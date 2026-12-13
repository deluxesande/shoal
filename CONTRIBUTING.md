# Contributing

Shoal uses the [Developer Certificate of Origin](https://developercertificate.org/) (DCO), not a contributor license agreement. Sign off each commit with `git commit -s`.

Use [just](https://just.systems/) for development tasks. Run `just` to list recipe groups from the `justfile`, `just build` to compile Shoal, and `just test lint` for Go changes. On Linux, `just test-all` also runs the live checks in `scripts/integration/`. Include a fixture or regression test when adding behavior.

The dashboard page and evidence templates live in `internal/api/dashboard/`, and the Tailwind input lives in `internal/api/dashboard/styles/dashboard.input.css`. After editing them, put the [Tailwind CSS v4.3.5 standalone CLI](https://github.com/tailwindlabs/tailwindcss/releases/tag/v4.3.5) on your `PATH` as `tailwindcss` and run `just web` (or `go generate ./internal/api/dashboard`). Commit the generated `*_templ.go` and `dashboard.css` files so normal Go builds don't need the generators.

For UI icons, add only the [Reicon](https://reicon.dev/) SVGs you use to `internal/api/dashboard/icons/reicon.templ` and record their source in `THIRD_PARTY_NOTICES.md`. Keep decorative icons hidden from assistive technology and label the control itself if it has no visible text.

## Releases

Add the version's changelog at `docs/releases/<version>.md` and update the installer and README version links. Run `just test-all` on Linux and `just stage` to build and checksum all six release binaries in `dist/`. From a clean, pushed commit, run `just deploy <version>` to tag it and publish the binaries, checksums, and release notes with GitHub CLI.
