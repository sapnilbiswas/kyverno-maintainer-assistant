// Package guardrail wraps the Kyverno CLI's JSON-payload policy evaluation
// to check a PR's changed-file list against a protected-path policy before
// any bot action proceeds.
//
// It shells out to `kyverno json scan` (an experimental subcommand that
// requires KYVERNO_EXPERIMENTAL=true in the environment) and interprets the
// CLI's exit code and stdout to produce a simple pass/fail result.
//
// Prerequisites:
//   - The `kyverno` CLI binary must be on PATH.
//   - KYVERNO_EXPERIMENTAL=true is set automatically in the subprocess env.
package guardrail

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Result represents the outcome of a policy evaluation.
type Result struct {
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

// Scan runs the Kyverno CLI policy scan against a JSON payload file.
// policyPath is the path to the ValidatingPolicy YAML file.
// payloadPath is the path to the JSON payload file containing the data to evaluate.
//
// Returns a Result indicating whether the payload passed the policy, along with
// any message from the CLI. Returns an error if the kyverno binary cannot be
// found or cannot be executed.
func Scan(policyPath, payloadPath string) (Result, error) {
	cmd := exec.Command("kyverno", "json", "scan",
		"--policy", policyPath,
		"--payload", payloadPath,
	)

	// Set KYVERNO_EXPERIMENTAL=true in the subprocess environment so
	// the experimental `json scan` subcommand is enabled.
	cmd.Env = append(cmd.Environ(), "KYVERNO_EXPERIMENTAL=true")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := strings.TrimSpace(stdout.String())

	if err != nil {
		// If the command failed, the policy likely blocked the payload.
		exitErr, ok := err.(*exec.ExitError)
		if ok && exitErr.ExitCode() != 0 {
			msg := output
			if msg == "" {
				msg = strings.TrimSpace(stderr.String())
			}
			if msg == "" {
				msg = fmt.Sprintf("policy check failed (exit code %d)", exitErr.ExitCode())
			}
			return Result{Passed: false, Message: msg}, nil
		}
		// Some other error (binary not found, permission denied, etc.)
		return Result{}, fmt.Errorf("executing kyverno CLI: %w", err)
	}

	return Result{Passed: true, Message: output}, nil
}
