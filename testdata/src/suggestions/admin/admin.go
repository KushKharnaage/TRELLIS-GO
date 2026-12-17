package admin

import "suggestions/processor"

// RunBatch uses only Process and Log (disjoint from user).
func RunBatch(p processor.DataProcessor) {
	p.Process()
	p.Log()
}
