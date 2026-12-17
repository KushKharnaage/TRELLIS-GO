package config_test

import (
	"os"
	"testing"

	"github.com/yourusername/go-trellis/internal/config"
)

func chdir(t *testing.T, dir string) {
	t.Helper()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(orig); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})
}

func TestLoadDefault(t *testing.T) {
	chdir(t, t.TempDir())

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Version != 1 {
		t.Errorf("Version = %d, want 1", cfg.Version)
	}
	if cfg.Output.Format != "human" {
		t.Errorf("Output.Format = %q, want %q", cfg.Output.Format, "human")
	}
	for _, name := range []string{"orphan", "split", "test-seam", "unused", "allocation"} {
		if !cfg.IsRuleEnabled(name) {
			t.Errorf("rule %q should be enabled by default", name)
		}
	}
}

func TestLoadFromFile(t *testing.T) {
	chdir(t, t.TempDir())

	content := `
version: 1
exclude:
  packages:
    - "internal/testutil"
  interfaces:
    - "pkg/processor.LegacyInterface"
rules:
  split:
    enabled: false
    min_methods: 5
  allocation:
    min_confidence: "high"
output:
  format: "json"
`
	if err := os.WriteFile(".trellis.yaml", []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(cfg.Exclude.Packages) != 1 || cfg.Exclude.Packages[0] != "internal/testutil" {
		t.Errorf("Exclude.Packages = %v, want [internal/testutil]", cfg.Exclude.Packages)
	}
	if cfg.IsRuleEnabled("split") {
		t.Error("split rule should be disabled")
	}
	for _, name := range []string{"orphan", "test-seam", "unused", "allocation"} {
		if !cfg.IsRuleEnabled(name) {
			t.Errorf("rule %q should still be enabled", name)
		}
	}
	if cfg.Rules.Split.MinMethods != 5 {
		t.Errorf("Split.MinMethods = %d, want 5", cfg.Rules.Split.MinMethods)
	}
	if cfg.Rules.Allocation.MinConfidence != "high" {
		t.Errorf("Allocation.MinConfidence = %q, want %q", cfg.Rules.Allocation.MinConfidence, "high")
	}
	if cfg.Output.Format != "json" {
		t.Errorf("Output.Format = %q, want %q", cfg.Output.Format, "json")
	}
}

func TestDefaultConfigRuleIndependence(t *testing.T) {
	cfg := config.DefaultConfig()
	disabled := false
	cfg.Rules.Split.Enabled = &disabled

	for _, name := range []string{"orphan", "test-seam", "unused", "allocation"} {
		if !cfg.IsRuleEnabled(name) {
			t.Errorf("rule %q was disabled when only split.enabled was set to false", name)
		}
	}
	if cfg.IsRuleEnabled("split") {
		t.Error("split rule should be disabled")
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{"invalid version", "version: 2", true},
		{"invalid format", "version: 1\noutput:\n  format: xml", true},
		{"invalid confidence", "version: 1\nrules:\n  allocation:\n    min_confidence: critical", true},
		{"valid config", "version: 1\noutput:\n  format: sarif", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chdir(t, t.TempDir())
			if err := os.WriteFile(".trellis.yaml", []byte(tt.content), 0644); err != nil {
				t.Fatal(err)
			}
			_, err := config.Load()
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestExclusions(t *testing.T) {
	cfg := &config.Config{
		Exclude: config.Exclude{
			Packages:   []string{"internal/testutil", "cmd/migration"},
			Interfaces: []string{"pkg/processor.LegacyInterface"},
		},
	}

	if !cfg.ShouldExcludePackage("internal/testutil") {
		t.Error("should exclude internal/testutil")
	}
	if !cfg.ShouldExcludePackage("internal/testutil/subpkg") {
		t.Error("should exclude internal/testutil/subpkg")
	}
	if cfg.ShouldExcludePackage("pkg/processor") {
		t.Error("should not exclude pkg/processor")
	}
	if !cfg.ShouldExcludeInterface("pkg/processor.LegacyInterface") {
		t.Error("should exclude pkg/processor.LegacyInterface")
	}
	if cfg.ShouldExcludeInterface("pkg/processor.NewInterface") {
		t.Error("should not exclude pkg/processor.NewInterface")
	}
}
