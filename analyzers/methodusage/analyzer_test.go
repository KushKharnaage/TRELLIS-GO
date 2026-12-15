package methodusage_test

import (
	"testing"

	"github.com/yourusername/go-trellis/analyzers/methodusage"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestMethodUsage(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), methodusage.Analyzer, "consumption")
}
