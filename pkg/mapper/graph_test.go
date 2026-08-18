package mapper

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// writeFile is a test helper that creates a Go source file inside the temp module.
func writeFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	abs := filepath.Join(root, relPath)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// setupSyntheticModule creates a small multi-package Go module under t.TempDir().
// Layout:
//
//	example.com/mod/
//	├── shared/
//	│   └── shared.go         (imported by both consumer_a and consumer_b)
//	├── consumer_a/
//	│   ├── a.go              (imports shared; HAS test file)
//	│   └── a_test.go
//	├── consumer_b/
//	│   └── b.go              (imports shared; NO test file)
//	└── leaf/
//	    ├── leaf.go           (no internal deps; HAS test file)
//	    └── leaf_test.go
func setupSyntheticModule(t *testing.T) (root, prefix string) {
	t.Helper()
	root = t.TempDir()
	prefix = "example.com/mod/"

	writeFile(t, root, "go.mod", "module example.com/mod\n\ngo 1.22\n")

	writeFile(t, root, "shared/shared.go",
		`package shared

func Hello() string { return "hello" }
`)

	writeFile(t, root, "consumer_a/a.go",
		`package consumer_a

import "example.com/mod/shared"

var _ = shared.Hello
`)

	writeFile(t, root, "consumer_a/a_test.go",
		`package consumer_a

import "testing"

func TestA(t *testing.T) {}
`)

	writeFile(t, root, "consumer_b/b.go",
		`package consumer_b

import "example.com/mod/shared"

var _ = shared.Hello
`)

	writeFile(t, root, "leaf/leaf.go",
		`package leaf

func Greet() string { return "hi" }
`)

	writeFile(t, root, "leaf/leaf_test.go",
		`package leaf

import "testing"

func TestLeaf(t *testing.T) {}
`)

	return root, prefix
}

func sorted(s []string) []string {
	sort.Strings(s)
	return s
}

// TestSharedChange verifies that modifying a shared package produces the correct
// blast radius and correctly splits UnitTested vs NeedsConformance.
func TestSharedChange(t *testing.T) {
	root, prefix := setupSyntheticModule(t)

	g := New(prefix)
	if err := g.Build(root); err != nil {
		t.Fatalf("Build: %v", err)
	}

	res, err := g.Affected([]string{"shared/shared.go"})
	if err != nil {
		t.Fatalf("Affected: %v", err)
	}

	// shared itself + consumer_a + consumer_b = 3
	if res.BlastRadius != 3 {
		t.Errorf("BlastRadius = %d, want 3", res.BlastRadius)
	}

	// consumer_a has tests, shared has no test file → depends on setup
	// consumer_b has no tests
	unitTested := sorted(res.UnitTested)
	conformance := sorted(res.NeedsConformance)

	// consumer_a has _test.go
	wantUnit := []string{"example.com/mod/consumer_a"}
	// shared and consumer_b have no _test.go
	wantConf := []string{"example.com/mod/consumer_b", "example.com/mod/shared"}

	if len(unitTested) != len(wantUnit) {
		t.Errorf("UnitTested = %v, want %v", unitTested, wantUnit)
	} else {
		for i := range wantUnit {
			if unitTested[i] != wantUnit[i] {
				t.Errorf("UnitTested[%d] = %q, want %q", i, unitTested[i], wantUnit[i])
			}
		}
	}

	if len(conformance) != len(wantConf) {
		t.Errorf("NeedsConformance = %v, want %v", conformance, wantConf)
	} else {
		for i := range wantConf {
			if conformance[i] != wantConf[i] {
				t.Errorf("NeedsConformance[%d] = %q, want %q", i, conformance[i], wantConf[i])
			}
		}
	}
}

// TestLeafChange verifies that a leaf package with no dependents has blast radius 1.
func TestLeafChange(t *testing.T) {
	root, prefix := setupSyntheticModule(t)

	g := New(prefix)
	if err := g.Build(root); err != nil {
		t.Fatalf("Build: %v", err)
	}

	res, err := g.Affected([]string{"leaf/leaf.go"})
	if err != nil {
		t.Fatalf("Affected: %v", err)
	}

	if res.BlastRadius != 1 {
		t.Errorf("BlastRadius = %d, want 1", res.BlastRadius)
	}
}

// TestPathResolution verifies that relative, absolute, and "." paths all resolve
// correctly to the same import path.
func TestPathResolution(t *testing.T) {
	root, prefix := setupSyntheticModule(t)

	g := New(prefix)
	if err := g.Build(root); err != nil {
		t.Fatalf("Build: %v", err)
	}

	tests := []struct {
		name string
		path string
	}{
		{"relative", "shared/shared.go"},
		{"absolute", filepath.Join(root, "shared/shared.go")},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := g.Affected([]string{tc.path})
			if err != nil {
				t.Fatalf("Affected(%q): %v", tc.path, err)
			}
			if res.BlastRadius != 3 {
				t.Errorf("BlastRadius = %d, want 3 for path %q", res.BlastRadius, tc.path)
			}
		})
	}

	// Test "." — resolves to the module root package itself.
	// The module root has no files in our fixture, so it's an unknown package.
	// This should still not error.
	res, err := g.Affected([]string{"./go.mod"})
	if err != nil {
		t.Fatalf("Affected(./go.mod): %v", err)
	}
	// Module root package has no dependents, so blast radius = 1 (just the seed).
	if res.BlastRadius != 1 {
		t.Errorf("BlastRadius for root = %d, want 1", res.BlastRadius)
	}
}

// TestAffectedBeforeBuild verifies that calling Affected before Build returns
// an error, not a panic.
func TestAffectedBeforeBuild(t *testing.T) {
	g := New("example.com/mod/")
	_, err := g.Affected([]string{"some/file.go"})
	if err == nil {
		t.Fatal("expected error when calling Affected before Build, got nil")
	}
}
