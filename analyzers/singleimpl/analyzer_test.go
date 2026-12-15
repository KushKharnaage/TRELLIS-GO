package singleimpl_test

import (
	"testing"

	"github.com/yourusername/go-trellis/analyzers/singleimpl"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestSingleImpl(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), singleimpl.Analyzer, "singleimpl")
}
