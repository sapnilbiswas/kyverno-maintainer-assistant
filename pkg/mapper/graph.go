// Package mapper implements a dependency-graph analyser that determines which
// packages are transitively affected by a set of changed files. It uses
// go/parser with parser.ImportsOnly to build a reverse import graph — this
// avoids requiring a working Go toolchain for the target module (important
// because kyverno/kyverno may pin a newer Go version than is locally available,
// and CI runners may block toolchain auto-download).
package mapper

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// DependencyGraph describes a reverse import graph built from Go source.
type DependencyGraph interface {
	// Build walks the module root and constructs the reverse import graph
	// by parsing every .go file's package clause and import list.
	Build(moduleRoot string) error

	// Affected returns every package transitively depending on the given
	// changed files (BFS over the reverse import graph), split by whether
	// the package has _test.go files.
	Affected(changedFiles []string) (AffectedResult, error)
}

// AffectedResult holds the output of an impact analysis.
type AffectedResult struct {
	Seeds            []string `json:"seeds"`
	UnitTested       []string `json:"unit_tested"`
	NeedsConformance []string `json:"needs_conformance"`
	BlastRadius      int      `json:"blast_radius"`
}

// New creates a new DependencyGraph. modulePrefix is the Go module path
// prefix used to identify internal imports (e.g. "github.com/kyverno/kyverno/").
// It must end with a "/".
func New(modulePrefix string) DependencyGraph {
	if !strings.HasSuffix(modulePrefix, "/") {
		modulePrefix += "/"
	}
	return &graph{
		modulePrefix: modulePrefix,
	}
}

// graph is the concrete implementation of DependencyGraph.
type graph struct {
	modulePrefix string
	moduleRoot   string // absolute path to the module root, set by Build
	built        bool

	// forward: importPath -> set of internal import paths it imports
	forward map[string]map[string]bool
	// reverse: importPath -> set of packages that import it
	reverse map[string]map[string]bool
	// hasTests: importPath -> true if the package directory contains _test.go files
	hasTests map[string]bool
}

// Build walks moduleRoot and constructs the forward and reverse import graphs.
func (g *graph) Build(moduleRoot string) error {
	absRoot, err := filepath.Abs(moduleRoot)
	if err != nil {
		return fmt.Errorf("resolving module root: %w", err)
	}

	g.moduleRoot = absRoot
	g.forward = make(map[string]map[string]bool)
	g.reverse = make(map[string]map[string]bool)
	g.hasTests = make(map[string]bool)

	fset := token.NewFileSet()

	err = filepath.Walk(absRoot, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return nil // skip inaccessible entries
		}

		// Skip well-known non-source directories.
		if info.IsDir() {
			base := info.Name()
			if base == "vendor" || base == ".git" || base == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}

		if !strings.HasSuffix(info.Name(), ".go") {
			return nil
		}

		// Determine the import path for this file's package.
		dir := filepath.Dir(path)
		relDir, err := filepath.Rel(absRoot, dir)
		if err != nil {
			return nil // skip on error
		}

		// Normalise: "." means the module root package.
		importPath := g.modulePrefix + filepath.ToSlash(relDir)
		if relDir == "." {
			importPath = strings.TrimSuffix(g.modulePrefix, "/")
		}

		// Track test files.
		if strings.HasSuffix(info.Name(), "_test.go") {
			g.hasTests[importPath] = true
		}

		// Parse import declarations only.
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			// Tolerate parse errors — skip and continue.
			return nil
		}

		// Ensure the package is in the forward map even if it has no internal imports.
		if g.forward[importPath] == nil {
			g.forward[importPath] = make(map[string]bool)
		}

		for _, imp := range f.Imports {
			// imp.Path.Value is a quoted string.
			impPath := strings.Trim(imp.Path.Value, `"`)
			if !strings.HasPrefix(impPath, g.modulePrefix) &&
				impPath != strings.TrimSuffix(g.modulePrefix, "/") {
				continue // external import — skip
			}

			g.forward[importPath][impPath] = true

			// Record the reverse edge.
			if g.reverse[impPath] == nil {
				g.reverse[impPath] = make(map[string]bool)
			}
			g.reverse[impPath][importPath] = true
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("walking module root: %w", err)
	}

	g.built = true
	return nil
}

// Affected performs BFS over the reverse graph starting from the packages
// containing the changed files.
func (g *graph) Affected(changedFiles []string) (AffectedResult, error) {
	if !g.built {
		return AffectedResult{}, fmt.Errorf("graph not built: call Build before Affected")
	}

	seeds := make(map[string]bool)
	for _, cf := range changedFiles {
		imp, err := g.resolveToImportPath(cf)
		if err != nil {
			return AffectedResult{}, fmt.Errorf("resolving %q: %w", cf, err)
		}
		seeds[imp] = true
	}

	// BFS from seeds over reverse edges.
	visited := make(map[string]bool)
	queue := make([]string, 0, len(seeds))
	for s := range seeds {
		queue = append(queue, s)
		visited[s] = true
	}

	for len(queue) > 0 {
		pkg := queue[0]
		queue = queue[1:]

		for dep := range g.reverse[pkg] {
			if !visited[dep] {
				visited[dep] = true
				queue = append(queue, dep)
			}
		}
	}

	result := AffectedResult{}
	seedList := make([]string, 0, len(seeds))
	for s := range seeds {
		seedList = append(seedList, s)
	}
	result.Seeds = seedList

	for pkg := range visited {
		if g.hasTests[pkg] {
			result.UnitTested = append(result.UnitTested, pkg)
		} else {
			result.NeedsConformance = append(result.NeedsConformance, pkg)
		}
	}

	result.BlastRadius = len(visited)
	return result, nil
}

// resolveToImportPath converts a changed file path (relative or absolute) to
// the Go import path of the package that contains it.
func (g *graph) resolveToImportPath(filePath string) (string, error) {
	var dir string
	if filepath.IsAbs(filePath) {
		dir = filepath.Dir(filePath)
	} else {
		dir = filepath.Dir(filepath.Join(g.moduleRoot, filePath))
	}

	relDir, err := filepath.Rel(g.moduleRoot, dir)
	if err != nil {
		return "", fmt.Errorf("cannot make %q relative to module root %q: %w", dir, g.moduleRoot, err)
	}

	if relDir == "." {
		return strings.TrimSuffix(g.modulePrefix, "/"), nil
	}

	return g.modulePrefix + filepath.ToSlash(relDir), nil
}
