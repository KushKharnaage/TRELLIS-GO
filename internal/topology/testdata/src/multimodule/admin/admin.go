package admin

import "multimodule/processor"

// RunBatch only uses Process and Log - disjoint from user.
func RunBatch(p processor.DataProcessor) {
	p.Process()
	p.Log()
}
