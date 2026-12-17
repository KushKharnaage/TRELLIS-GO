package output

import (
	"fmt"
	"io"
	"os"

	"github.com/yourusername/go-trellis/internal/suggestions"
)

// PrintHuman writes suggestions in a human-readable format.
func PrintHuman(w io.Writer, sugs []*suggestions.Suggestion) {
	if len(sugs) == 0 {
		fmt.Fprintln(w, "✓ No issues found.")
		return
	}

	// Group by interface for readability
	byInterface := make(map[string][]*suggestions.Suggestion)
	var order []string
	for _, s := range sugs {
		if _, exists := byInterface[s.InterfacePath]; !exists {
			order = append(order, s.InterfacePath)
		}
		byInterface[s.InterfacePath] = append(byInterface[s.InterfacePath], s)
	}

	for _, iface := range order {
		group := byInterface[iface]
		fmt.Fprintf(w, "\n%s\n", colorize(iface, colorBold))
		fmt.Fprintf(w, "  %s\n", colorize(group[0].Location, colorCyan))

		for _, s := range group {
			icon := typeIcon(s.Type)
			confBadge := confidenceBadge(s.Confidence)
			fmt.Fprintf(w, "  %s %s %s\n", icon, confBadge, s.Message)
			for _, detail := range s.Details {
				fmt.Fprintf(w, "      %s\n", colorize(detail, colorDim))
			}
		}
	}

	fmt.Fprintf(w, "\n%s\n", colorize(
		fmt.Sprintf("Found %d suggestion(s) across %d interface(s).",
			len(sugs), len(byInterface)),
		colorYellow,
	))
}

func typeIcon(t string) string {
	switch t {
	case "orphan":
		return colorize("○", colorRed)
	case "split":
		return colorize("◈", colorMagenta)
	case "test-seam":
		return colorize("◌", colorBlue)
	case "unused":
		return colorize("✗", colorRed)
	default:
		return "•"
	}
}

func confidenceBadge(c string) string {
	switch c {
	case "high":
		return colorize("[HIGH]", colorRed)
	case "medium":
		return colorize("[MED] ", colorYellow)
	case "low":
		return colorize("[LOW] ", colorDim)
	default:
		return "[?]"
	}
}

// ANSI color codes
const (
	colorReset   = "\033[0m"
	colorRed     = "\033[31m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorBlue    = "\033[34m"
	colorMagenta = "\033[35m"
	colorCyan    = "\033[36m"
	colorDim     = "\033[2m"
	colorBold    = "\033[1m"
)

func colorize(s, color string) string {
	// Respect NO_COLOR environment variable
	if noColor {
		return s
	}
	return color + s + colorReset
}

var noColor bool

func init() {
	// Check for NO_COLOR convention (https://no-color.org/)
	if _, exists := os.LookupEnv("NO_COLOR"); exists {
		noColor = true
	}
}
