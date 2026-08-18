# Runbook

Operational procedures for the kyverno-maintainer-assistant tooling.

## Running the Mapper CLI

```bash
# Build the mapper
go build -o mapper ./cmd/mapper

# Human-readable output
./mapper -root /path/to/kyverno -changed "pkg/engine/utils/utils.go"

# JSON output
./mapper -root /path/to/kyverno -changed "pkg/engine/utils/utils.go" -json

# With explicit module prefix
./mapper -root /path/to/kyverno \
  -module "github.com/kyverno/kyverno" \
  -changed "pkg/engine/utils/utils.go,cmd/cli/kubectl-kyverno/main.go" \
  -json
```

## Running the Guardrail Policy Check

Prerequisites:
- Install the [Kyverno CLI](https://kyverno.io/docs/kyverno-cli/)
- The `kyverno` binary must be on your `PATH`

```bash
# Create a payload JSON file with the changed files
echo '{"changed_files": ["pkg/engine/utils/utils.go"]}' > /tmp/payload.json

# Run the policy scan (KYVERNO_EXPERIMENTAL is set automatically by the Go wrapper)
KYVERNO_EXPERIMENTAL=true kyverno json scan \
  --policy policies/agent-safe-paths.yaml \
  --payload /tmp/payload.json
```

## Running Tests

```bash
# All tests (guardrail tests are skipped if kyverno CLI isn't installed)
go test ./...

# Mapper tests only
go test ./pkg/mapper/...

# Golden test against a real Kyverno clone
KYVERNO_REPO_PATH=/path/to/kyverno go test ./pkg/mapper/... -run TestGolden -v

# Guardrail tests (requires kyverno CLI on PATH)
go test ./pkg/guardrail/... -v
```

## Kill Switch / Audit Trail (placeholder)

*These procedures will be documented once `pkg/audit` and `pkg/github` are
built out:*

- **Kill switch:** How to disable the bot's auto-merge capability without
  uninstalling the GitHub App.
- **Audit trail:** How to query the OTel collector for bot decision traces.
- **Attestation verification:** How to verify in-toto attestations for
  automated merge decisions using cosign/sigstore tooling.
