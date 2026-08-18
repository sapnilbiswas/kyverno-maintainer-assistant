package guardrail

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// kyvernoCLIAvailable checks whether the kyverno binary is on PATH.
func kyvernoCLIAvailable(t *testing.T) {
	t.Helper()
	_, err := exec.LookPath("kyverno")
	if err != nil {
		t.Skip("kyverno CLI binary not found on PATH — skipping guardrail test. " +
			"Install from https://kyverno.io/docs/kyverno-cli/ to run this test.")
	}
}

// projectRoot returns the root of the project by navigating up from this test file.
func projectRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not determine test file location")
	}
	// This file is at pkg/guardrail/policy_test.go → project root is ../../
	return filepath.Join(filepath.Dir(thisFile), "..", "..")
}

// TestGuardrailBadPayload asserts that a payload touching a protected path
// (pkg/cosign/) is blocked by the agent-safe-paths policy.
func TestGuardrailBadPayload(t *testing.T) {
	kyvernoCLIAvailable(t)

	root := projectRoot(t)
	policy := filepath.Join(root, "policies", "agent-safe-paths.yaml")
	payload := filepath.Join(root, "testdata", "payload_bad.json")

	result, err := Scan(policy, payload)
	if err != nil {
		t.Fatalf("Scan returned error: %v", err)
	}

	if result.Passed {
		t.Error("expected policy to FAIL for bad payload, but it passed")
	}
	t.Logf("Bad payload result: passed=%v message=%q", result.Passed, result.Message)
}

// TestGuardrailGoodPayload asserts that a payload touching only safe paths
// passes the agent-safe-paths policy.
func TestGuardrailGoodPayload(t *testing.T) {
	kyvernoCLIAvailable(t)

	root := projectRoot(t)
	policy := filepath.Join(root, "policies", "agent-safe-paths.yaml")
	payload := filepath.Join(root, "testdata", "payload_good.json")

	result, err := Scan(policy, payload)
	if err != nil {
		t.Fatalf("Scan returned error: %v", err)
	}

	if !result.Passed {
		t.Errorf("expected policy to PASS for good payload, but it failed: %s", result.Message)
	}
	t.Logf("Good payload result: passed=%v message=%q", result.Passed, result.Message)
}
