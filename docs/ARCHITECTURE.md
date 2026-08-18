# Architecture

## Overview

`kyverno-maintainer-assistant` is a set of tools to help Kyverno maintainers
manage dependency updates and enforce safe-path policies for AI-assisted
contributions.

## Package Map

### `pkg/mapper` — Dependency Graph Analyser

**What it does:** Builds a reverse import graph from Go source code and
computes the "blast radius" of a set of changed files — i.e., every package
transitively affected by the change.

**Why AST parsing over `go list`:** The target repository (`kyverno/kyverno`)
may require a newer Go toolchain than is locally available. In CI environments,
toolchain auto-download may be blocked by network egress rules. By using
`go/parser` with `parser.ImportsOnly`, we avoid any dependency on a working
`go build` or `go list` — we only need to read `.go` source files.

**Algorithm:**
1. Walk the module directory tree, skipping `vendor/`, `.git/`, `node_modules/`.
2. For each `.go` file, parse only import declarations (`parser.ImportsOnly`).
3. Resolve each file's directory to a Go import path relative to the module root.
4. Build a forward import map (`pkg → set of internal packages it imports`).
5. Invert it to a reverse map (`pkg → set of packages that import it`).
6. Track which packages have `_test.go` files.
7. Given a set of changed files, resolve each to its package (seed), then BFS
   over the reverse map to find all transitively affected packages.
8. Split results into `UnitTested` (has `_test.go`) vs `NeedsConformance`
   (no Go tests — needs chainsaw conformance testing).

### `pkg/guardrail` — Protected-Path Policy

**What it does:** Wraps the Kyverno CLI's experimental `kyverno json scan`
subcommand to evaluate a PR's changed-file list against a Kyverno
`ValidatingPolicy` that blocks modifications to security-sensitive paths.

**Policy format:** Uses the `json.kyverno.io/v1alpha1` legacy JMESPath
assertion format, not the newer CEL `ValidatingPolicy` JSON mode. This is
deliberate — at time of writing, the CEL JSON mode's exact schema was not
confirmed against the installed CLI version. Migrating to CEL is a known
follow-up once the schema stabilises.

**Protected paths:**
- `pkg/cosign/` — signature verification logic
- `pkg/notary/` — Notary integration
- `api/kyverno/v1/` — core API types

### `pkg/github` — GitHub App (stub)

Will provide GitHub App authentication via `go-github` + `ghinstallation`,
webhook event handling, and PR comment/status posting. To be built in a later
mentorship phase.

### `pkg/github/classifier` — Dependabot PR Classifier (stub)

Will classify Dependabot PRs as patch/minor/major based on the version bump
in the PR title and the dependency's position in the import graph.

### `pkg/audit` — Observability & Attestation (stubs)

- `otel.go`: OpenTelemetry span per bot decision for traceability.
- `attest.go`: in-toto attestation signing via sigstore-go for tamper-evident
  audit trails.

### `cmd/mapper` — CLI Entry Point

Standalone CLI tool that accepts a module root and a list of changed files,
builds the dependency graph, and outputs the blast radius analysis as either
human-readable text or JSON.

### `cmd/bot` — GitHub App Entry Point (stub)

Will start an HTTP server for webhook events. To be built in a later phase.

## Golden Test Results

*This section should be updated after running the golden test against a real
clone of `kyverno/kyverno`:*

```
KYVERNO_REPO_PATH=/path/to/kyverno go test ./pkg/mapper/... -run TestGolden -v
```

*(Not yet run — update with actual numbers, date, and Kyverno commit hash
after running the test locally.)*
