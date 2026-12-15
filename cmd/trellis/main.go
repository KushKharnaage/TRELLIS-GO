package main

import (
	"github.com/yourusername/go-trellis/analyzers/methodusage"
	"github.com/yourusername/go-trellis/analyzers/singleimpl"
	"golang.org/x/tools/go/analysis/multichecker"
)

func main() {
	multichecker.Main(
		singleimpl.Analyzer,
		methodusage.Analyzer,
	)
}
