// Command bot is the GitHub App entry point for the kyverno-maintainer-assistant.
//
// This is a stub — the real implementation will:
//   - Start an HTTP server listening for GitHub webhook events.
//   - Use pkg/github for authentication and event handling.
//   - Use pkg/mapper to compute blast radius for changed files.
//   - Use pkg/guardrail to enforce protected-path policies.
//   - Use pkg/audit to record every decision with OTel spans and attestations.
//
// This will be built out in a later phase of the LFX mentorship.
package main

import "fmt"

func main() {
	fmt.Println("kyverno-maintainer-assistant bot — not yet implemented")
	fmt.Println("This will be built during the LFX mentorship Term 3 2026.")
}
