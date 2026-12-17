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

	// Pass nil to use default config
	suggestions := suggestions.Analyze(report, nil)

	// Verify we got the expected suggestions
	var splitCount, unusedCount, testSeamCount int
	for _, s := range suggestions {
		t.Logf("Suggestion: type=%s, interface=%s, message=%s", s.Type, s.InterfacePath, s.Message)
		switch s.Type {
		case "split":
			splitCount++
		case "unused":
			unusedCount++
		case "test-seam":
			testSeamCount++
		}
	}

	if splitCount != 1 {
		t.Errorf("expected 1 split suggestion, got %d", splitCount)
	}
	if unusedCount != 2 {
		t.Errorf("expected 2 unused suggestions, got %d", unusedCount)
	}
}
