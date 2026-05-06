# AGENTS.md

Read `/Users/artur/workspace/uvio/AGENTS.md` first, then this file before working in `docfinder`.

## Project Context

`docfinder` is a small Go CLI utility that extracts endpoint documentation from OpenAPI specs.

## Architecture

- `cmd/docfinder/main.go` — CLI: arg parsing (per-endpoint, list, schemas subcommands), `-api` and `-method` flags
- `internal/discover/` — locates restgate OpenAPI specs by API name, walking from cwd up through the workspace
- `internal/sourcemap/` — parses `src/root.yaml` as raw YAML to map path/schema names to their source files; returns empty maps for bundled specs
- `internal/generator/` — builds markdown from kin-openapi documents; emits `**Source:**` lines when a source map is present

## Working Rules

- Keep the tool focused on OpenAPI parsing and documentation extraction.
- Prefer deterministic output and stable formatting.
- This project uses `golangci-lint` with `.golangci-lint.yml` as the lint source of truth.
- For Go changes, review the logic first: parsing behavior, extraction rules, and output determinism.
- After the logic review passes, run `task fmt` to format all changed Go files, then run `task lint` and fix lint findings before handing work off.

## Commands

```bash
task build
task test
task fmt
task lint
task verify
```
