package singleimpl_test

import (
	"path/filepath"
	"testing"

	"github.com/yourusername/go-trellis/analyzers/singleimpl"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestSingleImpl(t *testing.T) {
	testData, err := filepath.Abs(filepath.Join("..", "..", "testdata", "src", "example"))
	if err != nil {
		t.Fatal(err)
	}
	// analysistest.Run will:
	// 1. Load the package in the example fixture directory
	// 2. Run our analyzer against them
	// 3. Verify that the diagnostics match the "// want" comments in the source file
	analysistest.Run(t, testData, singleimpl.Analyzer, ".")
}
