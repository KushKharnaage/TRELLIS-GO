package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the .trellis.yaml configuration file.
type Config struct {
	Version int     `yaml:"version"`
	Exclude Exclude `yaml:"exclude"`
	Rules   Rules   `yaml:"rules"`
	Output  Output  `yaml:"output"`
}

// Exclude defines packages and interfaces to skip.
type Exclude struct {
	Packages   []string `yaml:"packages"`
	Interfaces []string `yaml:"interfaces"`
}

// Rules configures individual suggestion types.
type Rules struct {
	Orphan     RuleConfig `yaml:"orphan"`
	Split      RuleConfig `yaml:"split"`
	TestSeam   RuleConfig `yaml:"test-seam"`
	Unused     RuleConfig `yaml:"unused"`
	Allocation RuleConfig `yaml:"allocation"`
}

// RuleConfig controls a single suggestion type.
type RuleConfig struct {
	Enabled       *bool  `yaml:"enabled"`
	MinMethods    int    `yaml:"min_methods"`
	MinConfidence string `yaml:"min_confidence"`
}

// Output controls output formatting.
type Output struct {
	Format string `yaml:"format"` // human, json, sarif
	File   string `yaml:"file"`
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		Version: 1,
		Exclude: Exclude{},
		Rules: Rules{
			Orphan:     RuleConfig{Enabled: boolPtr(true)},
			Split:      RuleConfig{Enabled: boolPtr(true), MinMethods: 3},
			TestSeam:   RuleConfig{Enabled: boolPtr(true)},
			Unused:     RuleConfig{Enabled: boolPtr(true)},
			Allocation: RuleConfig{Enabled: boolPtr(true), MinConfidence: "medium"},
		},
		Output: Output{Format: "human"},
	}
}

func boolPtr(value bool) *bool {
	return &value
}

// Load reads .trellis.yaml from the current directory.
// Returns default config if file doesn't exist.
func Load() (*Config, error) {
	cfg := DefaultConfig()

	configPath := ".trellis.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return cfg, nil // File doesn't exist, use defaults
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	// Validate
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

// Validate checks the config for errors.
func (c *Config) Validate() error {
	if c.Version != 1 {
		return fmt.Errorf("unsupported config version %d (expected 1)", c.Version)
	}

	validFormats := map[string]bool{"human": true, "json": true, "sarif": true}
	if c.Output.Format != "" && !validFormats[c.Output.Format] {
		return fmt.Errorf("invalid output format %q (valid: human, json, sarif)", c.Output.Format)
	}

	validConfidence := map[string]bool{"high": true, "medium": true, "low": true}
	if c.Rules.Allocation.MinConfidence != "" && !validConfidence[c.Rules.Allocation.MinConfidence] {
		return fmt.Errorf("invalid min_confidence %q (valid: high, medium, low)", c.Rules.Allocation.MinConfidence)
	}

	return nil
}

// IsRuleEnabled checks if a rule is enabled, considering config and defaults.
func (c *Config) IsRuleEnabled(ruleName string) bool {
	switch ruleName {
	case "orphan":
		return c.Rules.Orphan.Enabled == nil || *c.Rules.Orphan.Enabled
	case "split":
		return c.Rules.Split.Enabled == nil || *c.Rules.Split.Enabled
	case "test-seam":
		return c.Rules.TestSeam.Enabled == nil || *c.Rules.TestSeam.Enabled
	case "unused":
		return c.Rules.Unused.Enabled == nil || *c.Rules.Unused.Enabled
	case "allocation":
		return c.Rules.Allocation.Enabled == nil || *c.Rules.Allocation.Enabled
	default:
		return true
	}
}

// ShouldExcludePackage checks if a package should be excluded.
func (c *Config) ShouldExcludePackage(pkgPath string) bool {
	for _, excluded := range c.Exclude.Packages {
		if pkgPath == excluded || filepath.HasPrefix(pkgPath, excluded+"/") {
			return true
		}
	}
	return false
}

// ShouldExcludeInterface checks if an interface should be excluded.
func (c *Config) ShouldExcludeInterface(interfacePath string) bool {
	for _, excluded := range c.Exclude.Interfaces {
		if interfacePath == excluded {
			return true
		}
	}
	return false
}
