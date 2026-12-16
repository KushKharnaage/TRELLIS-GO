package loader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Module represents a loaded Go module with all its packages.
type Module struct {
	Path         string
	Packages     []*packages.Package
	TestPackages []*packages.Package
}

// Config controls how the module is loaded.
type Config struct {
	// Dir is the working directory for loading. Empty means current directory.
	Dir string
	// Patterns are the package patterns to load (e.g., "./...").
	Patterns []string
}

// Load loads a Go module and all its packages, filtering out external dependencies.
func Load(cfg Config) (*Module, error) {
	if len(cfg.Patterns) == 0 {
		cfg.Patterns = []string{"./..."}
	}

	pkgCfg := &packages.Config{
		Dir: cfg.Dir,
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedImports |
			packages.NeedDeps |
			packages.NeedTypes |
			packages.NeedSyntax |
			packages.NeedTypesInfo,
		Tests: true, // Include test files for mocking analysis
	}

	allPkgs, err := packages.Load(pkgCfg, cfg.Patterns...)
	if err != nil {
		return nil, fmt.Errorf("packages.Load: %w", err)
	}
	// Standalone GOPATH-style fixtures (and older integrations) can live inside
	// a repository that has a go.mod in an ancestor. Retry those directories
	// in GOPATH mode when normal module loading finds nothing.
	if len(allPkgs) == 0 && cfg.Dir != "" {
		gopathCfg := *pkgCfg
		gopathCfg.Env = append(os.Environ(),
			"GO111MODULE=off",
			"GOPATH="+filepath.Dir(cfg.Dir),
		)
		allPkgs, err = packages.Load(&gopathCfg, cfg.Patterns...)
		if err != nil {
			return nil, fmt.Errorf("packages.Load (GOPATH fallback): %w", err)
		}
	}

	// Check for package-level errors
	var loadErrors []string
	for _, pkg := range allPkgs {
		for _, e := range pkg.Errors {
			loadErrors = append(loadErrors, e.Error())
		}
	}
	if len(loadErrors) > 0 {
		return nil, fmt.Errorf("package load errors:\n%s", strings.Join(loadErrors, "\n"))
	}

	// Determine the module path from the root packages.
	// The module path is the shortest PkgPath among root packages (non-test).
	modulePath, err := detectModulePath(allPkgs)
	if err != nil {
		return nil, err
	}

	// Filter: keep only packages within the target module.
	// This excludes stdlib, third-party deps, etc.
	var filtered []*packages.Package
	seen := make(map[string]bool)
	var testPackages []*packages.Package
	seenTests := make(map[string]bool)
	for _, pkg := range allPkgs {
		if pkg.Name == "" {
			continue
		}

		// The generated test binary is not a source package to analyze.
		if strings.HasSuffix(pkg.PkgPath, ".test") {
			continue
		}

		// Skip packages outside our module
		if !isInModule(pkg.PkgPath, modulePath) {
			continue
		}

		// Retain test variants separately so tests can be analyzed without
		// duplicating package declarations or implementations.
		if isTestVariant(pkg) {
			if !seenTests[pkg.ID] {
				seenTests[pkg.ID] = true
				testPackages = append(testPackages, pkg)
			}
			continue
		}

		// Deduplicate (test variants share PkgPath with main package)
		if seen[pkg.PkgPath] {
			continue
		}
		seen[pkg.PkgPath] = true

		filtered = append(filtered, pkg)
	}

	return &Module{
		Path:         modulePath,
		Packages:     filtered,
		TestPackages: testPackages,
	}, nil
}

// detectModulePath finds the module path by looking at the root packages.
func detectModulePath(pkgs []*packages.Package) (string, error) {
	var paths []string
	for _, pkg := range pkgs {
		if isTestVariant(pkg) || pkg.PkgPath == "" || strings.HasSuffix(pkg.PkgPath, ".test") {
			continue
		}
		// Skip stdlib (no dots in path, or starts with known prefixes)
		if !strings.Contains(pkg.PkgPath, ".") && !strings.Contains(pkg.PkgPath, "/") {
			continue
		}
		paths = append(paths, pkg.PkgPath)
	}

	if len(paths) == 0 {
		return "", fmt.Errorf("could not detect module path: no valid packages found")
	}

	common := strings.Split(paths[0], "/")
	for _, pkgPath := range paths[1:] {
		parts := strings.Split(pkgPath, "/")
		i := 0
		for i < len(common) && i < len(parts) && common[i] == parts[i] {
			i++
		}
		common = common[:i]
	}

	if len(common) == 0 {
		shortest := paths[0]
		for _, pkgPath := range paths[1:] {
			if len(pkgPath) < len(shortest) {
				shortest = pkgPath
			}
		}
		return shortest, nil
	}

	// The module path is the common prefix. For simplicity, we use the
	// shortest root package path. This works for most single-module projects.
	// For multi-module workspaces, users should specify the module path explicitly.
	return strings.Join(common, "/"), nil
}

func isTestVariant(pkg *packages.Package) bool {
	if pkg.ForTest != "" {
		return true
	}
	for _, file := range pkg.GoFiles {
		if strings.HasSuffix(file, "_test.go") {
			return true
		}
	}
	return false
}

// isInModule checks if a package path belongs to the target module.
func isInModule(pkgPath, modulePath string) bool {
	return pkgPath == modulePath || strings.HasPrefix(pkgPath, modulePath+"/")
}
