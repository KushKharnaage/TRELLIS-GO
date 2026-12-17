package main

import (
	"fmt"
	"log"
	"sort"

	"github.com/yourusername/go-trellis/internal/loader"
	"github.com/yourusername/go-trellis/internal/topology"
)

func main() {
	// Load the test module
	mod, err := loader.Load(loader.Config{
		Dir:      "internal/topology/testdata/src/multimodule",
		Patterns: []string{"./..."},
	})
	if err != nil {
		log.Fatalf("loader.Load: %v", err)
	}

	fmt.Printf("Module: %s\n", mod.Path)
	fmt.Printf("Packages loaded: %d\n\n", len(mod.Packages))

	for _, pkg := range mod.Packages {
		fmt.Printf("  - %s (go files: %d)\n", pkg.PkgPath, len(pkg.GoFiles))
	}
	fmt.Println()

	// Collect topology
	report, err := topology.Collect(mod)
	if err != nil {
		log.Fatalf("topology.Collect: %v", err)
	}

	// Print interfaces
	fmt.Printf("=== INTERFACES (%d) ===\n", len(report.Interfaces))
	for named, decl := range report.Interfaces {
		fmt.Printf("\nInterface: %s.%s\n", decl.PkgPath, decl.Name)
		fmt.Printf("  Exported: %v\n", decl.IsExported)
		fmt.Printf("  Generic: %v\n", decl.IsGeneric)
		fmt.Printf("  All methods: %v\n", decl.Methods)
		fmt.Printf("  Explicit methods: %v\n", decl.ExplicitMethods)
		fmt.Printf("  Embedded interfaces: %v\n", decl.EmbeddedInterfaces)
		fmt.Printf("  Implementations: %d\n", len(decl.Implementations))
		for _, impl := range decl.Implementations {
			fmt.Printf("    - %s.%s\n", impl.PkgPath, impl.TypeName)
		}
		_ = named
	}

	// Print usages grouped by caller
	fmt.Printf("\n=== USAGES (%d) ===\n", len(report.Usages))

	byCaller := make(map[string][]string)
	for _, u := range report.Usages {
		key := fmt.Sprintf("%s.%s", u.CallerPkg, u.CallerFunc)
		byCaller[key] = append(byCaller[key], u.MethodName)
	}

	var callers []string
	for caller := range byCaller {
		callers = append(callers, caller)
	}
	sort.Strings(callers)

	for _, caller := range callers {
		methods := byCaller[caller]
		sort.Strings(methods)
		fmt.Printf("  %s: %v\n", caller, methods)
	}

	// Print orphan analysis
	fmt.Printf("\n=== ORPHAN ANALYSIS ===\n")
	for _, decl := range report.Interfaces {
		methodUsage := make(map[string]int)
		for _, u := range report.Usages {
			if u.InterfaceKey == decl.NamedType {
				methodUsage[u.MethodName]++
			}
		}

		var orphans []string
		for _, method := range decl.Methods {
			if methodUsage[method] == 0 {
				orphans = append(orphans, method)
			}
		}

		if len(orphans) > 0 {
			fmt.Printf("  %s.%s has orphan methods: %v\n", decl.PkgPath, decl.Name, orphans)
		}
	}

	// Print disjoint cluster analysis
	fmt.Printf("\n=== DISJOINT CLUSTER ANALYSIS ===\n")
	for _, decl := range report.Interfaces {
		clusters := make(map[string]map[string]bool)
		for _, u := range report.Usages {
			if u.InterfaceKey != decl.NamedType {
				continue
			}
			callerKey := fmt.Sprintf("%s.%s", u.CallerPkg, u.CallerFunc)
			if clusters[callerKey] == nil {
				clusters[callerKey] = make(map[string]bool)
			}
			clusters[callerKey][u.MethodName] = true
		}

		if len(clusters) >= 2 {
			var callerKeys []string
			for k := range clusters {
				callerKeys = append(callerKeys, k)
			}
			sort.Strings(callerKeys)

			for i := 0; i < len(callerKeys); i++ {
				for j := i + 1; j < len(callerKeys); j++ {
					clusterA := clusters[callerKeys[i]]
					clusterB := clusters[callerKeys[j]]

					overlap := false
					for method := range clusterA {
						if clusterB[method] {
							overlap = true
							break
						}
					}

					if !overlap {
						var methodsA, methodsB []string
						for m := range clusterA {
							methodsA = append(methodsA, m)
						}
						for m := range clusterB {
							methodsB = append(methodsB, m)
						}
						sort.Strings(methodsA)
						sort.Strings(methodsB)

						fmt.Printf("  %s.%s: DISJOINT clusters detected\n", decl.PkgPath, decl.Name)
						fmt.Printf("    Cluster 1 (%s): %v\n", callerKeys[i], methodsA)
						fmt.Printf("    Cluster 2 (%s): %v\n", callerKeys[j], methodsB)
					}
				}
			}
		}
	}
}
