package main

import (
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"sort"

	"github.com/yourusername/go-trellis/internal/loader"
	"github.com/yourusername/go-trellis/internal/topology"
)

func main() {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatal("could not locate demo source")
	}
	fixtureDir := filepath.Join(filepath.Dir(thisFile), "..", "..", "internal", "topology", "testdata", "src")
	mod, err := loader.Load(loader.Config{
		Dir:      fixtureDir,
		Patterns: []string{"multimodule/..."},
	})
	if err != nil {
		log.Fatalf("loader.Load: %v", err)
	}

	report, err := topology.Collect(mod)
	if err != nil {
		log.Fatalf("topology.Collect: %v", err)
	}

	fmt.Printf("Module: %s\nPackages loaded: %d\n", mod.Path, len(mod.Packages))
	for _, pkg := range mod.Packages {
		fmt.Printf("  - %s\n", pkg.PkgPath)
	}
	fmt.Printf("Test package variants: %d (test sources are marked in usages)\n", len(mod.TestPackages))

	interfaces := make([]*topology.InterfaceDecl, 0, len(report.Interfaces))
	for _, decl := range report.Interfaces {
		interfaces = append(interfaces, decl)
	}
	sort.Slice(interfaces, func(i, j int) bool {
		if interfaces[i].PkgPath != interfaces[j].PkgPath {
			return interfaces[i].PkgPath < interfaces[j].PkgPath
		}
		return interfaces[i].Name < interfaces[j].Name
	})

	fmt.Printf("\n=== INTERFACES (%d) ===\n", len(interfaces))
	for _, decl := range interfaces {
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
	}

	byCaller := make(map[string][]string)
	testCallers := make(map[string]bool)
	methodUsage := make(map[*topology.InterfaceDecl]map[string]int)
	for _, usage := range report.Usages {
		caller := fmt.Sprintf("%s.%s", usage.CallerPkg, usage.CallerFunc)
		byCaller[caller] = append(byCaller[caller], usage.MethodName)
		testCallers[caller] = testCallers[caller] || usage.IsTestFile
		for _, decl := range interfaces {
			if decl.NamedType == usage.InterfaceKey {
				if methodUsage[decl] == nil {
					methodUsage[decl] = make(map[string]int)
				}
				methodUsage[decl][usage.MethodName]++
				break
			}
		}
	}

	callers := make([]string, 0, len(byCaller))
	for caller := range byCaller {
		callers = append(callers, caller)
	}
	sort.Strings(callers)
	fmt.Printf("\n=== USAGES (%d) ===\n", len(report.Usages))
	for _, caller := range callers {
		methods := byCaller[caller]
		sort.Strings(methods)
		if testCallers[caller] {
			caller += " [test]"
		}
		fmt.Printf("  %s: %v\n", caller, methods)
	}

	fmt.Println("\n=== ORPHAN ANALYSIS ===")
	for _, decl := range interfaces {
		var orphans []string
		for _, method := range decl.Methods {
			if methodUsage[decl][method] == 0 {
				orphans = append(orphans, method)
			}
		}
		if len(orphans) > 0 {
			fmt.Printf("  %s.%s has orphan methods: %v\n", decl.PkgPath, decl.Name, orphans)
		}
	}

	fmt.Println("\n=== DISJOINT CLUSTER ANALYSIS ===")
	for _, decl := range interfaces {
		clusters := make(map[string]map[string]bool)
		for _, usage := range report.Usages {
			if usage.InterfaceKey != decl.NamedType {
				continue
			}
			caller := fmt.Sprintf("%s.%s", usage.CallerPkg, usage.CallerFunc)
			if clusters[caller] == nil {
				clusters[caller] = make(map[string]bool)
			}
			clusters[caller][usage.MethodName] = true
		}

		clusterCallers := make([]string, 0, len(clusters))
		for caller := range clusters {
			clusterCallers = append(clusterCallers, caller)
		}
		sort.Strings(clusterCallers)
		for i := 0; i < len(clusterCallers); i++ {
			for j := i + 1; j < len(clusterCallers); j++ {
				left, right := clusters[clusterCallers[i]], clusters[clusterCallers[j]]
				overlap := false
				for method := range left {
					if right[method] {
						overlap = true
						break
					}
				}
				if overlap {
					continue
				}
				fmt.Printf("  %s.%s: DISJOINT clusters detected\n", decl.PkgPath, decl.Name)
				fmt.Printf("    Cluster 1 (%s): %v\n", clusterCallers[i], sortedKeys(left))
				fmt.Printf("    Cluster 2 (%s): %v\n", clusterCallers[j], sortedKeys(right))
			}
		}
	}
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
