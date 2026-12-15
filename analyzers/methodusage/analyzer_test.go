package methodusage_test

import (
	"path/filepath"
	"testing"

	"github.com/yourusername/go-trellis/analyzers/methodusage"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestMethodUsage(t *testing.T) {
	testData, err := filepath.Abs(filepath.Join("..", "..", "testdata", "src", "consumption"))
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, testData, methodusage.Analyzer, ".")
}
