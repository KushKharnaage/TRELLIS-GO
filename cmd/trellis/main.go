package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/yourusername/go-trellis/internal/config"
	"github.com/yourusername/go-trellis/internal/loader"
	"github.com/yourusername/go-trellis/internal/output"
	"github.com/yourusername/go-trellis/internal/suggestions"
	"github.com/yourusername/go-trellis/internal/topology"
)

func main() {
	// --- Flag Definitions ---
	typesFlag := flag.String("type", "",
		"Filter by suggestion type (comma-separated: orphan,split,test-seam,unused)")
	confidenceFlag := flag.String("confidence", "",
		"Filter by confidence level (comma-separated: high,medium,low)")
	outputFormatFlag := flag.String("output-format", "",
		"Output format: human, json, sarif (overrides config file)")
	jsonFlag := flag.Bool("json", false,
		"Shorthand for --output-format=json; false selects human")
	outputFile := flag.String("output", "",
		"Write output to file instead of stdout")
	quietFlag := flag.Bool("quiet", false,
		"Suppress all output; only set exit code")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "trellis — interface topology & allocation sentinel\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  trellis [flags] [pattern]\n\n")
		fmt.Fprintf(os.Stderr, "The pattern is a Go package pattern (default: ./...).\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nConfiguration:\n")
		fmt.Fprintf(os.Stderr, "  Place a .trellis.yaml file in the current directory to configure\n")
		fmt.Fprintf(os.Stderr, "  exclusions, rule thresholds, and output format. CLI flags override\n")
		fmt.Fprintf(os.Stderr, "  config file values.\n")
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  trellis ./...                               # Analyze entire module\n")
		fmt.Fprintf(os.Stderr, "  trellis --type=split ./pkg/...              # Only split suggestions\n")
		fmt.Fprintf(os.Stderr, "  trellis --output-format=sarif ./...         # SARIF for GitHub Code Scanning\n")
		fmt.Fprintf(os.Stderr, "  trellis --json --output=report.json         # JSON report for CI\n")
		fmt.Fprintf(os.Stderr, "  trellis --confidence=high ./...             # High-confidence only\n")
		fmt.Fprintf(os.Stderr, "\nExit codes:\n")
		fmt.Fprintf(os.Stderr, "  0  No suggestions found\n")
		fmt.Fprintf(os.Stderr, "  1  Suggestions found\n")
		fmt.Fprintf(os.Stderr, "  2  Error (load failure, invalid flags, etc.)\n")
	}

	flag.Parse()
	jsonFlagSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "json" {
			jsonFlagSet = true
		}
	})

	if *outputFormatFlag != "" {
		validFormats := map[string]bool{"human": true, "json": true, "sarif": true}
		if !validFormats[*outputFormatFlag] {
			fmt.Fprintf(os.Stderr, "Error: invalid --output-format %q (valid: human, json, sarif)\n", *outputFormatFlag)
			os.Exit(2)
		}
	}

	// --- Load Configuration ---
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(2)
	}

	// --- CLI Flags Override Config ---
	if *outputFormatFlag != "" {
		cfg.Output.Format = *outputFormatFlag
	} else if *jsonFlag {
		cfg.Output.Format = "json"
	} else if jsonFlagSet {
		cfg.Output.Format = "human"
	}
	if *outputFile != "" {
		cfg.Output.File = *outputFile
	}

	// --- Parse Filters ---
	typeFilter := parseCSV(*typesFlag)
	confidenceFilter := parseCSV(*confidenceFlag)

	if err := validateFilters(typeFilter, confidenceFilter); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	// --- Determine Package Pattern ---
	pattern := "./..."
	if flag.NArg() > 0 {
		pattern = flag.Arg(0)
	}

	// --- Load Module ---
	mod, err := loader.Load(loader.Config{Patterns: []string{pattern}})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading module: %v\n", err)
		os.Exit(2)
	}

	if len(mod.Packages) == 0 {
		fmt.Fprintf(os.Stderr, "No packages found matching %q\n", pattern)
		os.Exit(2)
	}

	if !*quietFlag {
		fmt.Fprintf(os.Stderr, "Analyzing module: %s (%d packages)\n",
			mod.Path, len(mod.Packages))
	}

	// --- Collect Topology ---
	report, err := topology.Collect(mod)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error collecting topology: %v\n", err)
		os.Exit(2)
	}

	if !*quietFlag {
		fmt.Fprintf(os.Stderr, "Found %d interfaces, %d usages\n",
			len(report.Interfaces), len(report.Usages))
	}

	// --- Generate Suggestions (with config) ---
	allSuggestions := suggestions.Analyze(report, cfg)

	// --- Apply Filters ---
	filtered := applyFilters(allSuggestions, typeFilter, confidenceFilter)

	// --- Output ---
	var writer = os.Stdout
	if cfg.Output.File != "" {
		f, err := os.Create(cfg.Output.File)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
			os.Exit(2)
		}
		defer f.Close()
		writer = f
	}

	if !*quietFlag {
		switch cfg.Output.Format {
		case "json":
			if err := output.PrintJSON(writer, mod.Path, filtered); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing JSON: %v\n", err)
				os.Exit(2)
			}
		case "sarif":
			if err := output.PrintSARIF(writer, mod.Path, filtered); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing SARIF: %v\n", err)
				os.Exit(2)
			}
		default: // "human"
			output.PrintHuman(writer, filtered)
		}
	}

	// --- Exit Code ---
	if len(filtered) > 0 {
		os.Exit(1)
	}
	os.Exit(0)
}

// parseCSV splits a comma-separated flag value into a set.
func parseCSV(s string) map[string]bool {
	if s == "" {
		return nil
	}
	result := make(map[string]bool)
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			result[part] = true
		}
	}
	return result
}

// validateFilters ensures filter values are recognized.
func validateFilters(types, confidences map[string]bool) error {
	validTypes := map[string]bool{
		"orphan": true, "split": true, "test-seam": true, "unused": true,
	}
	validConfidence := map[string]bool{
		"high": true, "medium": true, "low": true,
	}

	for t := range types {
		if !validTypes[t] {
			return fmt.Errorf("unknown suggestion type %q (valid: orphan, split, test-seam, unused)", t)
		}
	}
	for c := range confidences {
		if !validConfidence[c] {
			return fmt.Errorf("unknown confidence level %q (valid: high, medium, low)", c)
		}
	}
	return nil
}

// applyFilters returns only suggestions matching the given filters.
// An empty filter set means "no filtering" (all pass).
func applyFilters(sugs []*suggestions.Suggestion, types, confidences map[string]bool) []*suggestions.Suggestion {
	if len(types) == 0 && len(confidences) == 0 {
		return sugs
	}

	var result []*suggestions.Suggestion
	for _, s := range sugs {
		if len(types) > 0 && !types[s.Type] {
			continue
		}
		if len(confidences) > 0 && !confidences[s.Confidence] {
			continue
		}
		result = append(result, s)
	}
	return result
}
