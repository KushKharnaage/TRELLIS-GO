package suggestions

// Suggestion represents an actionable finding for the developer.
type Suggestion struct {
	// Type is one of: "orphan", "split", "test-seam", "unused"
	Type string

	// Confidence is "high", "medium", or "low"
	Confidence string

	// InterfacePath is the fully qualified interface name (e.g., "pkg/processor.DataProcessor")
	InterfacePath string

	// Location is the file:line of the interface declaration
	Location string

	// Message is the human-readable explanation
	Message string

	// Details contains supporting evidence (method names, caller lists, etc.)
	Details []string
}
