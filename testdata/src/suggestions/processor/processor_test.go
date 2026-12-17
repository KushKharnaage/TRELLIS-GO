package processor

import "testing"

func TestDataProcessor(t *testing.T) {
	var p DataProcessor = Impl{}
	p.Validate() // Only used in test
}
