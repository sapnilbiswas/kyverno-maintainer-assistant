# kyverno-maintainer-assistant

Guardrail policy + dependency-graph mapper, built to support an LFX
Mentorship Term 3 2026 proposal for Kyverno (issue #16665).

## What This Does

1. **Dependency Graph Mapper** (`pkg/mapper`): Analyses Go source code using
   AST parsing to build a reverse import graph and compute the "blast radius"
   of file changes — which packages are transitively affected and which have
   unit tests vs. need conformance testing.

2. **Guardrail Policy** (`pkg/guardrail` + `policies/`): A Kyverno
   `ValidatingPolicy` that blocks AI bot modifications to security-sensitive
   paths (`pkg/cosign/`, `pkg/notary/`, `api/kyverno/v1/`), enforced via the
   `kyverno json scan` CLI.

3. **Dependabot Classifier Bot** (`pkg/github` + `cmd/bot`): *Stub* — will
   classify Dependabot PRs by severity and auto-merge safe patches while
   flagging major bumps for human review.

## Quick Start

```bash
# Build everything
go build ./...

# Run all tests (guardrail tests skip if kyverno CLI isn't installed)
go test ./...

# Run the mapper CLI
go run ./cmd/mapper -root /path/to/go/module -changed "pkg/foo/bar.go" -json
```

## Prerequisites

- Go 1.22+
- [Kyverno CLI](https://kyverno.io/docs/kyverno-cli/) (for guardrail tests
  and the guardrail-check CI workflow)

## Project Structure

```
cmd/mapper/       CLI entry point for blast-radius analysis
cmd/bot/          GitHub App entry point (stub)
pkg/mapper/       Reverse import graph + BFS impact analysis
pkg/guardrail/    Kyverno policy evaluation wrapper
pkg/github/       GitHub App auth + Dependabot classifier (stubs)
pkg/audit/        OTel observability + sigstore attestation (stubs)
policies/         Kyverno ValidatingPolicy YAML
testdata/         Test fixtures for guardrail
docs/             Architecture and operational documentation
```

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for detailed design rationale
and [docs/RUNBOOK.md](docs/RUNBOOK.md) for operational procedures.

## Status

The mapper and guardrail logic in this repo were built and tested with
AI-assisted tooling during proposal preparation. I have verified that
`go build ./...` and `go test ./...` pass locally, reviewed the mapper's
reverse-import-graph logic and its synthetic test fixtures for correctness,
and confirmed the guardrail policy YAML matches the `kyverno-json`
`ValidatingPolicy` schema. Rebuilding this hands-on with my mentor is
explicit Week 1–2 work if this proposal is accepted — this repo is a
starting point, not a finished claim of independent authorship.

## License

This project is part of an LFX Mentorship proposal for the
[Kyverno](https://github.com/kyverno/kyverno) project.
