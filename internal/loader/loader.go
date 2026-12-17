package loader

import (
	"fmt"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Module represents a loaded Go module with all its internal packages.
type Module struct {
	Path         string
	Packages     []*packages.Package // Production packages
	TestPackages []*packages.Package // Test variant packages (e.g., "pkg.test")
}

// Config controls how the module is loaded.
type Config struct {
	Dir      string
	Patterns []string
}

// Load loads a Go module and all its internal packages, strictly filtering out
// the standard library, third-party dependencies, and sibling workspace modules.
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
			packages.NeedTypesInfo |
			packages.NeedModule, // Source of truth from go.mod
		Tests: true,
	}

	allPkgs, err := packages.Load(pkgCfg, cfg.Patterns...)
	if err != nil {
		return nil, fmt.Errorf("packages.Load: %w", err)
	}

	// Check for package-level errors
	var loadErrors []string
	for _, pkg := range allPkgs {
		for _, e := range pkg.Errors {
			if !strings.Contains(e.Msg, "no Go files") {
				loadErrors = append(loadErrors, e.Error())
			}
		}
	}
	if len(loadErrors) > 0 {
		return nil, fmt.Errorf("package load errors:\n%s", strings.Join(loadErrors, "\n"))
	}

	// 1. Discover the Target Module Path from the first valid package.
	var targetModulePath string
	for _, pkg := range allPkgs {
		if pkg.Module != nil && pkg.Module.Path != "" {
			targetModulePath = pkg.Module.Path
			break
		}
	}

	if targetModulePath == "" {
		return nil, fmt.Errorf("could not detect target module path: ensure you are running inside a valid Go module (go.mod)")
	}

	// 2. Filter strictly by module identity, separating production and test variants.
	var filtered []*packages.Package
	var testFiltered []*packages.Package
	seen := make(map[string]bool)
	testSeen := make(map[string]bool)

	for _, pkg := range allPkgs {
		// SKIP: Standard library (pkg.Module is nil)
		if pkg.Module == nil {
			continue
		}

		// SKIP: Third-party dependencies or sibling workspace modules
		if pkg.Module.Path != targetModulePath {
			continue
		}

		// Separate test variants for package-under-test. A package copy is a
		// test variant when it contains _test.go files.
		isTestVariant := pkg.ForTest != "" ||
			strings.Contains(pkg.ID, " [") && strings.HasSuffix(pkg.ID, "]")
		if !isTestVariant {
			for _, file := range pkg.GoFiles {
				if strings.HasSuffix(file, "_test.go") {
					isTestVariant = true
					break
				}
			}
		}
		if isTestVariant {
			if !testSeen[pkg.PkgPath] {
				testFiltered = append(testFiltered, pkg)
				testSeen[pkg.PkgPath] = true
			}
			continue
		}
		if strings.HasSuffix(pkg.PkgPath, ".test") {
			continue
		}

		// SKIP: Empty or duplicate production packages
		if pkg.Name == "" || seen[pkg.PkgPath] {
			continue
		}
		seen[pkg.PkgPath] = true

		filtered = append(filtered, pkg)
	}

	return &Module{
		Path:         targetModulePath,
		Packages:     filtered,
		TestPackages: testFiltered,
	}, nil
}
