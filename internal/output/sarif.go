package output

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/yourusername/go-trellis/internal/suggestions"
)

// SARIF v2.1.0 structures
type SARIFReport struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []SARIFRun `json:"runs"`
}

type SARIFRun struct {
	Tool    SARIFTool     `json:"tool"`
	Results []SARIFResult `json:"results"`
}

type SARIFTool struct {
	Driver SARIFDriver `json:"driver"`
}

type SARIFDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version"`
	InformationURI string      `json:"informationUri"`
	Rules          []SARIFRule `json:"rules"`
}

type SARIFRule struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	ShortDescription SARIFMessage    `json:"shortDescription"`
	HelpURI          string          `json:"helpUri,omitempty"`
	DefaultConfig    SARIFRuleConfig `json:"defaultConfiguration"`
}

type SARIFRuleConfig struct {
	Level string `json:"level"`
}

type SARIFResult struct {
	RuleID     string                 `json:"ruleId"`
	Level      string                 `json:"level"`
	Message    SARIFMessage           `json:"message"`
	Locations  []SARIFLocation        `json:"locations"`
	Properties map[string]interface{} `json:"properties,omitempty"`
}

type SARIFMessage struct {
	Text string `json:"text"`
}

type SARIFLocation struct {
	PhysicalLocation SARIFPhysicalLocation `json:"physicalLocation"`
}

type SARIFPhysicalLocation struct {
	ArtifactLocation SARIFArtifactLocation `json:"artifactLocation"`
	Region           SARIFRegion           `json:"region"`
}

type SARIFArtifactLocation struct {
	URI       string `json:"uri"`
	URIBaseID string `json:"uriBaseId,omitempty"`
}

type SARIFRegion struct {
	StartLine   int `json:"startLine"`
	StartColumn int `json:"startColumn,omitempty"`
}

// PrintSARIF writes suggestions in SARIF v2.1.0 format.
func PrintSARIF(w io.Writer, modulePath string, sugs []*suggestions.Suggestion) error {
	// Build rules (deduplicated)
	rulesMap := make(map[string]SARIFRule)
	for _, s := range sugs {
		ruleID, level := mapSuggestionToRule(s.Type, s.Confidence)
		if _, exists := rulesMap[ruleID]; !exists {
			rulesMap[ruleID] = SARIFRule{
				ID:   ruleID,
				Name: ruleID,
				ShortDescription: SARIFMessage{
					Text: getRuleDescription(s.Type),
				},
				DefaultConfig: SARIFRuleConfig{
					Level: level,
				},
			}
		}
	}

	var rules []SARIFRule
	for _, rule := range rulesMap {
		rules = append(rules, rule)
	}

	// Build results
	var results []SARIFResult
	for _, s := range sugs {
		ruleID, level := mapSuggestionToRule(s.Type, s.Confidence)

		// Parse location (file:line)
		file, line := parseLocation(s.Location)

		// Make path relative to module root
		relPath := makeRelativePath(file, s.InterfacePath, modulePath)

		result := SARIFResult{
			RuleID: ruleID,
			Level:  level,
			Message: SARIFMessage{
				Text: s.Message,
			},
			Locations: []SARIFLocation{
				{
					PhysicalLocation: SARIFPhysicalLocation{
						ArtifactLocation: SARIFArtifactLocation{
							URI: relPath,
						},
						Region: SARIFRegion{
							StartLine: line,
						},
					},
				},
			},
		}

		// Add details as properties
		if len(s.Details) > 0 {
			result.Properties = map[string]interface{}{
				"details": strings.Join(s.Details, "\n"),
			}
		}

		results = append(results, result)
	}

	report := SARIFReport{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs: []SARIFRun{
			{
				Tool: SARIFTool{
					Driver: SARIFDriver{
						Name:           "trellis",
						Version:        "0.1.0",
						InformationURI: "https://github.com/yourusername/go-trellis",
						Rules:          rules,
					},
				},
				Results: results,
			},
		},
	}

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

// mapSuggestionToRule maps suggestion type and confidence to SARIF rule ID and level.
func mapSuggestionToRule(sugType, confidence string) (string, string) {
	var ruleID, level string

	switch sugType {
	case "orphan":
		ruleID = "TRELLIS001"
		level = "warning"
	case "split":
		ruleID = "TRELLIS002"
		level = "note"
	case "test-seam":
		ruleID = "TRELLIS003"
		level = "note"
	case "unused":
		ruleID = "TRELLIS004"
		level = "warning"
	default:
		ruleID = "TRELLIS999"
		level = "none"
	}

	// Adjust level based on confidence
	if confidence == "low" {
		level = "note"
	}

	return ruleID, level
}

// getRuleDescription returns a human-readable description for each rule.
func getRuleDescription(sugType string) string {
	switch sugType {
	case "orphan":
		return "Method has no production usages"
	case "split":
		return "Interface has disjoint usage clusters suggesting it should be split"
	case "test-seam":
		return "Method is only used in test files"
	case "unused":
		return "Interface is never used anywhere in the module"
	default:
		return "Unknown suggestion type"
	}
}

// parseLocation extracts file and line from "file:line" format.
func parseLocation(location string) (string, int) {
	parts := strings.Split(location, ":")
	if len(parts) != 2 {
		return location, 1
	}

	file := parts[0]
	line := 1
	if _, err := fmt.Sscanf(parts[1], "%d", &line); err != nil {
		line = 1
	}

	return file, line
}

// makeRelativePath builds a module-relative source path from the package path
// and source filename recorded in a suggestion.
func makeRelativePath(file, interfacePath, modulePath string) string {
	separator := strings.LastIndex(interfacePath, ".")
	if separator == -1 {
		return filepath.ToSlash(file)
	}

	packagePath := interfacePath[:separator]
	relativePackagePath := packagePath
	if packagePath == modulePath {
		relativePackagePath = ""
	} else if strings.HasPrefix(packagePath, modulePath+"/") {
		relativePackagePath = strings.TrimPrefix(packagePath, modulePath+"/")
	}

	if filepath.IsAbs(file) {
		file = filepath.Base(file)
	} else if filepath.Dir(file) != "." {
		return filepath.ToSlash(file)
	}

	return filepath.ToSlash(filepath.Join(relativePackagePath, file))
}
