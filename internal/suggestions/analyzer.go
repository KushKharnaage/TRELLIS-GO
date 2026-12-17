package suggestions

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yourusername/go-trellis/internal/topology"
)

// Analyze takes a ModuleReport and produces actionable suggestions.
func Analyze(report *topology.ModuleReport) []*Suggestion {
	var suggestions []*Suggestion

	// Pre-compute: for each interface, build method -> callers map
	// and detect "phantom orphans" (methods used via parent interfaces)
	methodUsageByParent := buildParentUsageMap(report)

	for _, decl := range report.Interfaces {
		// Interfaces with fewer than three methods are too small for split analysis
		// and do not benefit from orphan/split suggestions.
		if len(decl.Methods) < 3 {
			continue
		}

		// Check if this is a public API with external implementations
		isPublicAPI := isPublicAPIWithExternalImpls(decl, report)

		// Collect production and test usages per method
		methodStats := collectMethodStats(decl, report)

		// Check for unused interface (zero total usages)
		totalUsages := 0
		for _, stats := range methodStats {
			totalUsages += len(stats.ProductionCallers) + len(stats.TestCallers)
		}
		if totalUsages == 0 {
			suggestions = append(suggestions, &Suggestion{
				Type:          "unused",
				Confidence:    "high",
				InterfacePath: formatInterfacePath(decl),
				Location:      formatLocation(decl),
				Message: fmt.Sprintf(
					"Interface %q has %d methods but is never used anywhere in the module. "+
						"Consider removing it if it is dead code.",
					decl.Name, len(decl.Methods),
				),
				Details: []string{fmt.Sprintf("Methods: %v", decl.Methods)},
			})
			continue
		}

		// Orphan & Test-Seam Detection
		if !isPublicAPI {
			for _, method := range decl.Methods {
				stats := methodStats[method]
				if stats == nil {
					stats = &MethodStats{}
				}

				// Check if this method is used via a parent interface (phantom orphan)
				if isUsedViaParent(decl, method, methodUsageByParent) {
					continue
				}

				if len(stats.ProductionCallers) == 0 {
					if len(stats.TestCallers) > 0 {
						// Test seam
						suggestions = append(suggestions, &Suggestion{
							Type:          "test-seam",
							Confidence:    "medium",
							InterfacePath: formatInterfacePath(decl),
							Location:      formatLocation(decl),
							Message: fmt.Sprintf(
								"Method %q of interface %q is only used in test files. "+
									"This may be an intentional testing seam, or dead code.",
								method, decl.Name,
							),
							Details: []string{fmt.Sprintf("Test callers: %v", stats.TestCallers)},
						})
					} else {
						// True orphan
						suggestions = append(suggestions, &Suggestion{
							Type:          "orphan",
							Confidence:    "high",
							InterfacePath: formatInterfacePath(decl),
							Location:      formatLocation(decl),
							Message: fmt.Sprintf(
								"Method %q of interface %q has no production usages anywhere in the module. "+
									"Consider removing it if it is no longer needed.",
								method, decl.Name,
							),
							Details: []string{},
						})
					}
				}
			}
		}

		// Disjoint Cluster Detection (Splitting Suggestions)
		if len(decl.Methods) >= 3 {
			splitSuggestions := detectDisjointClusters(decl, report)
			suggestions = append(suggestions, splitSuggestions...)
		}
	}

	// Sort for deterministic output
	sortSuggestions(suggestions)

	return suggestions
}

// MethodStats tracks production and test usages of a method.
type MethodStats struct {
	ProductionCallers []string
	TestCallers       []string
}

// collectMethodStats builds a per-method usage map for an interface.
func collectMethodStats(decl *topology.InterfaceDecl, report *topology.ModuleReport) map[string]*MethodStats {
	stats := make(map[string]*MethodStats)
	for _, method := range decl.Methods {
		stats[method] = &MethodStats{}
	}

	for _, usage := range report.Usages {
		if usage.InterfaceKey != decl.NamedType {
			continue
		}
		if stats[usage.MethodName] == nil {
			stats[usage.MethodName] = &MethodStats{}
		}

		callerKey := fmt.Sprintf("%s.%s", usage.CallerPkg, usage.CallerFunc)
		if usage.IsTestFile {
			stats[usage.MethodName].TestCallers = appendUnique(
				stats[usage.MethodName].TestCallers, callerKey)
		} else {
			stats[usage.MethodName].ProductionCallers = appendUnique(
				stats[usage.MethodName].ProductionCallers, callerKey)
		}
	}

	// Sort for deterministic output
	for _, s := range stats {
		sort.Strings(s.ProductionCallers)
		sort.Strings(s.TestCallers)
	}

	return stats
}

// buildParentUsageMap tracks which methods are used via parent interfaces.
// This helps detect "phantom orphans" - methods that look unused on interface A
// but are actually used via interface B which embeds A.
func buildParentUsageMap(report *topology.ModuleReport) map[string]map[string]bool {
	// Key: "parentPkg.parentName" -> method name -> true
	result := make(map[string]map[string]bool)

	// Map usage facts on parent interfaces back to their embedded interfaces.
	for _, usage := range report.Usages {
		parent := report.Interfaces[usage.InterfaceKey]
		if parent == nil {
			continue
		}

		for _, embedded := range parent.EmbeddedInterfaces {
			for _, child := range report.Interfaces {
				if child.Name != embedded || child.PkgPath != parent.PkgPath {
					continue
				}

				childKey := formatInterfaceDeclKey(child)
				if result[childKey] == nil {
					result[childKey] = make(map[string]bool)
				}
				result[childKey][usage.MethodName] = true
			}
		}
	}

	return result
}

// isUsedViaParent checks if a method of an interface is used via a parent interface
// that embeds this interface. This prevents false "orphan" reports for embedded methods.
func isUsedViaParent(decl *topology.InterfaceDecl, method string, methodUsageByParent map[string]map[string]bool) bool {
	// For now, we use a simple heuristic: if the method is in the ExplicitMethods list,
	// it's not embedded, so it can't be a phantom orphan.

	// Check if this method is promoted (not explicitly declared)
	isExplicit := false
	for _, m := range decl.ExplicitMethods {
		if m == method {
			isExplicit = true
			break
		}
	}

	if isExplicit {
		return false // Not a phantom orphan
	}

	key := formatInterfaceDeclKey(decl)
	return methodUsageByParent[key] != nil && methodUsageByParent[key][method]
}

func formatInterfaceDeclKey(decl *topology.InterfaceDecl) string {
	return fmt.Sprintf("%s.%s", decl.PkgPath, decl.Name)
}

// isPublicAPIWithExternalImpls checks if an interface is a public API with external implementations.
func isPublicAPIWithExternalImpls(decl *topology.InterfaceDecl, report *topology.ModuleReport) bool {
	if !decl.IsExported {
		return false
	}

	// Check if there are implementations outside the module
	modulePrefix := report.ModulePath + "/"
	for _, impl := range decl.Implementations {
		if impl.PkgPath != decl.PkgPath && !strings.HasPrefix(impl.PkgPath, modulePrefix) {
			return true // External implementation found
		}
	}

	// Also check if there are NO implementations at all (might be for external users)
	if len(decl.Implementations) == 0 {
		return true
	}

	return false
}

// detectDisjointClusters finds groups of callers that use mutually exclusive method subsets.
func detectDisjointClusters(decl *topology.InterfaceDecl, report *topology.ModuleReport) []*Suggestion {
	// Build caller -> method set map (production only)
	callerMethods := make(map[string]map[string]bool)
	for _, usage := range report.Usages {
		if usage.InterfaceKey != decl.NamedType || usage.IsTestFile {
			continue
		}
		callerKey := fmt.Sprintf("%s.%s", usage.CallerPkg, usage.CallerFunc)
		if callerMethods[callerKey] == nil {
			callerMethods[callerKey] = make(map[string]bool)
		}
		callerMethods[callerKey][usage.MethodName] = true
	}

	if len(callerMethods) < 2 {
		return nil // Need at least 2 callers to find disjointness
	}

	// Build method co-occurrence: two methods are "linked" if they appear together
	// in at least one caller's usage set.
	methodLinks := make(map[string]map[string]bool)
	for _, methods := range callerMethods {
		methodList := make([]string, 0, len(methods))
		for m := range methods {
			methodList = append(methodList, m)
		}
		sort.Strings(methodList)

		for i := 0; i < len(methodList); i++ {
			for j := i + 1; j < len(methodList); j++ {
				m1, m2 := methodList[i], methodList[j]
				if methodLinks[m1] == nil {
					methodLinks[m1] = make(map[string]bool)
				}
				methodLinks[m1][m2] = true
				if methodLinks[m2] == nil {
					methodLinks[m2] = make(map[string]bool)
				}
				methodLinks[m2][m1] = true
			}
		}
	}

	// Find connected components using union-find
	components := findConnectedComponents(decl.Methods, methodLinks)

	if len(components) < 2 {
		return nil // All methods are linked, no split needed
	}

	// Build the suggestion
	var details []string
	for i, comp := range components {
		sort.Strings(comp)
		details = append(details, fmt.Sprintf("Cluster %d: %v", i+1, comp))
	}

	// Find example callers for each cluster
	callerExamples := make(map[int][]string)
	for caller, methods := range callerMethods {
		for i, comp := range components {
			for _, m := range comp {
				if methods[m] {
					callerExamples[i] = appendUnique(callerExamples[i], caller)
					break
				}
			}
		}
	}
	for i := range callerExamples {
		sort.Strings(callerExamples[i])
		if len(callerExamples[i]) > 3 {
			callerExamples[i] = append(callerExamples[i][:3], "...")
		}
		details = append(details, fmt.Sprintf("Example callers for cluster %d: %v", i+1, callerExamples[i]))
	}

	return []*Suggestion{{
		Type:          "split",
		Confidence:    "high",
		InterfacePath: formatInterfacePath(decl),
		Location:      formatLocation(decl),
		Message: fmt.Sprintf(
			"Interface %q has %d methods that form %d disjoint usage clusters. "+
				"Consider splitting into smaller, focused interfaces.",
			decl.Name, len(decl.Methods), len(components),
		),
		Details: details,
	}}
}

// findConnectedComponents uses union-find to group methods that are co-used.
func findConnectedComponents(methods []string, links map[string]map[string]bool) [][]string {
	parent := make(map[string]string)
	for _, m := range methods {
		parent[m] = m
	}

	var find func(string) string
	find = func(x string) string {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}

	union := func(a, b string) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[ra] = rb
		}
	}

	for m1, neighbors := range links {
		for m2 := range neighbors {
			union(m1, m2)
		}
	}

	// Group by root
	components := make(map[string][]string)
	for _, m := range methods {
		root := find(m)
		components[root] = append(components[root], m)
	}

	var result [][]string
	for _, comp := range components {
		result = append(result, comp)
	}

	// Sort components for deterministic output (by first method name)
	sort.Slice(result, func(i, j int) bool {
		sort.Strings(result[i])
		sort.Strings(result[j])
		return result[i][0] < result[j][0]
	})

	return result
}

// formatInterfacePath returns "pkg/path.InterfaceName"
func formatInterfacePath(decl *topology.InterfaceDecl) string {
	return fmt.Sprintf("%s.%s", decl.PkgPath, decl.Name)
}

// formatLocation returns "file:line"
func formatLocation(decl *topology.InterfaceDecl) string {
	return fmt.Sprintf("%s:%d", filepath.Base(decl.FileName), decl.Line)
}

// appendUnique appends s to slice if not already present.
func appendUnique(slice []string, s string) []string {
	for _, existing := range slice {
		if existing == s {
			return slice
		}
	}
	return append(slice, s)
}

// sortSuggestions sorts suggestions for deterministic output.
func sortSuggestions(suggestions []*Suggestion) {
	sort.Slice(suggestions, func(i, j int) bool {
		if suggestions[i].InterfacePath != suggestions[j].InterfacePath {
			return suggestions[i].InterfacePath < suggestions[j].InterfacePath
		}
		if suggestions[i].Type != suggestions[j].Type {
			return suggestions[i].Type < suggestions[j].Type
		}
		return suggestions[i].Message < suggestions[j].Message
	})
}
