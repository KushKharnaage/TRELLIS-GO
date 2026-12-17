package output

import (
	"encoding/json"
	"io"

	"github.com/yourusername/go-trellis/internal/suggestions"
)

// JSONReport is the top-level JSON output structure.
type JSONReport struct {
	Module      string                    `json:"module"`
	TotalCount  int                       `json:"total_count"`
	Suggestions []*suggestions.Suggestion `json:"suggestions"`
}

// PrintJSON writes suggestions as structured JSON.
func PrintJSON(w io.Writer, modulePath string, sugs []*suggestions.Suggestion) error {
	report := JSONReport{
		Module:      modulePath,
		TotalCount:  len(sugs),
		Suggestions: sugs,
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}
