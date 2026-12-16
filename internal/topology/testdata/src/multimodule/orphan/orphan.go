package orphan

import "multimodule/processor"

// DoNothing accepts the interface but never calls any methods.
func DoNothing(p processor.DataProcessor) {
	// Zero usage - should be flagged
}
