// Command mapper is a CLI tool that computes the blast radius of a set of
// changed Go source files within a module by building and querying a reverse
// import graph.
//
// Usage:
//
//	mapper -root /path/to/module -changed "pkg/foo/bar.go,pkg/baz/qux.go" [-json]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/sapnilbiswas/kyverno-maintainer-assistant/pkg/mapper"
)

func main() {
	root := flag.String("root", ".", "path to the Go module root")
	changed := flag.String("changed", "", "comma-separated list of changed files (relative to module root)")
	jsonOut := flag.Bool("json", false, "emit machine-readable JSON output instead of human-readable text")
	modulePrefix := flag.String("module", "", "Go module import path prefix (auto-detected from go.mod if empty)")
	flag.Parse()

	if *changed == "" {
		fmt.Fprintln(os.Stderr, "error: -changed flag is required")
		flag.Usage()
		os.Exit(1)
	}

	prefix := *modulePrefix
	if prefix == "" {
		prefix = detectModulePrefix(*root)
	}

	g := mapper.New(prefix)
	if err := g.Build(*root); err != nil {
		fmt.Fprintf(os.Stderr, "error building graph: %v\n", err)
		os.Exit(1)
	}

	files := strings.Split(*changed, ",")
	for i := range files {
		files[i] = strings.TrimSpace(files[i])
	}

	result, err := g.Affected(files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error computing affected packages: %v\n", err)
		os.Exit(1)
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(result); err != nil {
			fmt.Fprintf(os.Stderr, "error encoding JSON: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Human-readable output: print go test commands for unit-tested packages.
	fmt.Printf("Blast radius: %d packages\n\n", result.BlastRadius)

	if len(result.UnitTested) > 0 {
		fmt.Println("Packages with unit tests (run these):")
		for _, pkg := range result.UnitTested {
			fmt.Printf("  go test %s\n", pkg)
		}
		fmt.Println()
	}

	if len(result.NeedsConformance) > 0 {
		fmt.Println("Packages without unit tests (need conformance/chainsaw tests):")
		for _, pkg := range result.NeedsConformance {
			fmt.Printf("  %s\n", pkg)
		}
	}
}

// detectModulePrefix reads the go.mod file from root and extracts the module path.
func detectModulePrefix(root string) string {
	data, err := os.ReadFile(root + "/go.mod")
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not read go.mod: %v\n", err)
		return ""
	}

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module"))
		}
	}
	return ""
}
