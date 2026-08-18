# Workflow

Development workflow for the kyverno-maintainer-assistant project.

## Branching Strategy

One subsystem per PR — mapper, guardrail, and bot land separately. This keeps
reviews focused and makes CI failures easy to attribute.

## Definition of Done

Every PR carries its own passing tests before review. Definition of done per
phase is a CI check going green, not a subjective read.

### Phase 1: Mapper
- [ ] `pkg/mapper` implementation complete
- [ ] `pkg/mapper/graph_test.go` passes with synthetic fixtures
- [ ] `pkg/mapper/golden_test.go` skips cleanly (or passes with real data)
- [ ] `cmd/mapper` builds and runs standalone
- [ ] CI green on the mapper PR

### Phase 2: Guardrail
- [ ] `policies/agent-safe-paths.yaml` validated against kyverno CLI
- [ ] `pkg/guardrail/policy.go` wraps `kyverno json scan` correctly
- [ ] `pkg/guardrail/policy_test.go` passes (or skips if no kyverno CLI)
- [ ] `.github/workflows/guardrail-check.yaml` runs on PRs
- [ ] CI green on the guardrail PR

### Phase 3: Bot
- [ ] `pkg/github/app.go` implements GitHub App authentication
- [ ] `pkg/github/classifier.go` classifies Dependabot PRs
- [ ] `pkg/audit/otel.go` emits OTel spans per decision
- [ ] `cmd/bot` serves webhooks and integrates all subsystems
- [ ] End-to-end test with a staging GitHub App installation
- [ ] CI green on the bot PR

## Code Review Expectations

- All Go code must pass `go vet` and `go test ./...`
- Every new package must have at least one test file
- Stub packages must compile and have a doc comment explaining future work
