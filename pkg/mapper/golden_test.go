package mapper

import (
	"os"
	"testing"
)

// TestGoldenKyvernoUtils is a regression test that runs the mapper against a
// real local clone of kyverno/kyverno. It is skipped unless the environment
// variable KYVERNO_REPO_PATH is set to the path of a local checkout.
//
// Two cases are checked:
//   - pkg/engine/utils/utils.go — a shared low-level utility.
//     Expect a LARGE blast radius (double-digit+).
//   - cmd/cli/kubectl-kyverno/commands/oci/push/command.go — a leaf CLI command.
//     Expect a SMALL blast radius (single digits).
//
// We intentionally use threshold-based assertions rather than exact numbers
// because Kyverno's source changes over time. If you run this test for real,
// record the actual numbers and commit hash in docs/ARCHITECTURE.md.
func TestGoldenKyvernoUtils(t *testing.T) {
	repoPath := os.Getenv("KYVERNO_REPO_PATH")
	if repoPath == "" {
		t.Skip("KYVERNO_REPO_PATH not set — skipping golden test against real Kyverno repo")
	}

	g := New("github.com/kyverno/kyverno/")
	if err := g.Build(repoPath); err != nil {
		t.Fatalf("Build(%q): %v", repoPath, err)
	}

	t.Run("shared_utility", func(t *testing.T) {
		res, err := g.Affected([]string{"pkg/engine/utils/utils.go"})
		if err != nil {
			t.Fatalf("Affected: %v", err)
		}
		t.Logf("pkg/engine/utils/utils.go blast radius: %d", res.BlastRadius)
		t.Logf("  UnitTested:       %d packages", len(res.UnitTested))
		t.Logf("  NeedsConformance: %d packages", len(res.NeedsConformance))

		// A shared low-level utility should affect many packages.
		if res.BlastRadius < 10 {
			t.Errorf("BlastRadius = %d, expected >= 10 for a shared utility", res.BlastRadius)
		}
	})

	t.Run("leaf_cli_command", func(t *testing.T) {
		res, err := g.Affected([]string{"cmd/cli/kubectl-kyverno/commands/oci/push/command.go"})
		if err != nil {
			t.Fatalf("Affected: %v", err)
		}
		t.Logf("cmd/cli/kubectl-kyverno/commands/oci/push/command.go blast radius: %d", res.BlastRadius)
		t.Logf("  UnitTested:       %d packages", len(res.UnitTested))
		t.Logf("  NeedsConformance: %d packages", len(res.NeedsConformance))

		// A leaf CLI subcommand should have very few dependents.
		if res.BlastRadius > 5 {
			t.Errorf("BlastRadius = %d, expected <= 5 for a leaf CLI command", res.BlastRadius)
		}
	})
}
