# pdfify — Claude Code Guidelines

## Project Overview

Go CLI tool that converts Markdown to beautiful PDFs via Docker (pandoc + XeLaTeX + mermaid-cli).

## Development

All builds and tasks go through `mise` — never invoke `go` directly. `mise.toml` pins the toolchain; calling `go` directly risks GOTOOLCHAIN auto-downloading a different version.

- **Build:** `mise run build`
- **Test:** `mise run test`
- **Lint:** `mise run lint`
- **Format:** `mise run fmt`
- **Dev (build + run):** `mise run dev -- examples/basic.md`

Keep the Go version in `mise.toml` and `go.mod` aligned (currently 1.26).

## Architecture

- `cmd/pdfify/main.go` — Cobra CLI, all subcommands
- `internal/config/` — Three-tier config (CLI > frontmatter > preferences)
- `internal/theme/` — Theme definitions (default, party)
- `internal/converter/` — Markdown preprocessing + LaTeX preamble generation
- `internal/docker/` — Docker image lifecycle (build, inspect, run)
- `internal/server/` — HTTP server for --watch and --edit modes
- `internal/updater/` — Self-update via GitHub Releases
- `internal/ui/` — Terminal output formatting
- `internal/taglines/` — Fun one-liners

## Rules

- CGO_ENABLED=0 always
- Run tests after every change
- Update README.md and DESIGN.md with code changes
- All exported functions need doc comments
