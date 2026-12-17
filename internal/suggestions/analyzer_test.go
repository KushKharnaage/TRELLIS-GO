package suggestions_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/yourusername/go-trellis/internal/loader"
	"github.com/yourusername/go-trellis/internal/suggestions"
	"github.com/yourusername/go-trellis/internal/topology"
)

func TestAnalyze(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	testdataDir := filepath.Join(filepath.Dir(thisFile), "..", "..", "testdata", "src", "suggestions")

	mod, err := loader.Load(loader.Config{
		Dir:      testdataDir,
		Patterns: []string{"./..."},
	})
	if err != nil {
		t.Fatalf("loader.Load: %v", err)
	}

	report, err := topology.Collect(mod)
	if err != nil {
		t.Fatalf("topology.Collect: %v", err)
	}

	findings := suggestions.Analyze(report)

	var splitCount, unusedCount, orphanCount, testSeamCount int
	for _, finding := range findings {
		t.Logf("Suggestion: type=%s, interface=%s, message=%s", finding.Type, finding.InterfacePath, finding.Message)
		switch finding.Type {
		case "split":
			splitCount++
		case "unused":
			unusedCount++
		case "orphan":
			orphanCount++
		case "test-seam":
			testSeamCount++
		}
	}

	if splitCount != 1 {
		t.Errorf("expected 1 split suggestion, got %d", splitCount)
	}
	if unusedCount != 1 {
		t.Errorf("expected 1 unused suggestion, got %d", unusedCount)
	}
	if orphanCount != 0 {
		t.Errorf("expected 0 orphan suggestions, got %d", orphanCount)
	}
	if testSeamCount != 0 {
		t.Errorf("expected 0 test-seam suggestions, got %d", testSeamCount)
	}
}
