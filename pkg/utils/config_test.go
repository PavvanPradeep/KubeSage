package utils

import (
	"os"
	"path/filepath"
	"testing"

	"KubeSage/pkg/rules"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.AI.Provider != "openai" {
		t.Errorf("expected openai provider, got %q", cfg.AI.Provider)
	}
	if cfg.Remediation.MaxRetries != 3 {
		t.Errorf("expected 3 max retries, got %d", cfg.Remediation.MaxRetries)
	}
	if cfg.Remediation.AutoApprove {
		t.Error("expected auto_approve to be false by default")
	}
}

func TestLoadConfig_NotFound(t *testing.T) {
	orig, _ := os.Getwd()
	defer func() { _ = os.Chdir(orig) }()

	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected error when config not found: %v", err)
	}
	if cfg.AI.Provider != "openai" {
		t.Errorf("expected default provider when config not found, got %q", cfg.AI.Provider)
	}
}

func TestLoadConfig_FromFile(t *testing.T) {
	orig, _ := os.Getwd()
	defer func() { _ = os.Chdir(orig) }()

	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}

	configYAML := `
ai:
  provider: ollama
  model: llama3
rules:
  disabled:
    - no-latest-tag
  severity_override:
    missing-resource-limits: CRITICAL
remediation:
  max_retries: 5
  cooldown_seconds: 60
`
	if err := os.WriteFile(filepath.Join(tmp, ".kubesage.yaml"), []byte(configYAML), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AI.Provider != "ollama" {
		t.Errorf("expected ollama provider, got %q", cfg.AI.Provider)
	}
	if cfg.AI.Model != "llama3" {
		t.Errorf("expected llama3 model, got %q", cfg.AI.Model)
	}
	if len(cfg.Rules.Disabled) != 1 || cfg.Rules.Disabled[0] != "no-latest-tag" {
		t.Errorf("expected 1 disabled rule, got %v", cfg.Rules.Disabled)
	}
	if cfg.Rules.SeverityOverride["missing-resource-limits"] != "CRITICAL" {
		t.Errorf("unexpected severity override: %v", cfg.Rules.SeverityOverride)
	}
	if cfg.Remediation.MaxRetries != 5 {
		t.Errorf("expected 5 max retries, got %d", cfg.Remediation.MaxRetries)
	}
}

func TestFilterIssues(t *testing.T) {
	cfg := &Config{
		Rules: RulesConfig{Disabled: []string{"no-latest-tag"}},
	}
	issues := []rules.Issue{
		{Rule: "no-latest-tag", Severity: rules.SeverityHigh},
		{Rule: "missing-resource-limits", Severity: rules.SeverityHigh},
	}

	filtered := cfg.FilterIssues(issues)
	if len(filtered) != 1 {
		t.Fatalf("expected 1 issue after filtering, got %d", len(filtered))
	}
	if filtered[0].Rule != "missing-resource-limits" {
		t.Errorf("wrong rule kept: %q", filtered[0].Rule)
	}
}

func TestFilterIssues_NoneDisabled(t *testing.T) {
	cfg := DefaultConfig()
	issues := []rules.Issue{
		{Rule: "no-latest-tag", Severity: rules.SeverityHigh},
	}
	if got := cfg.FilterIssues(issues); len(got) != 1 {
		t.Errorf("expected issue to pass through when nothing disabled")
	}
}

func TestApplySeverityOverrides(t *testing.T) {
	cfg := &Config{
		Rules: RulesConfig{
			SeverityOverride: map[string]string{"no-latest-tag": "CRITICAL"},
		},
	}
	issues := []rules.Issue{
		{Rule: "no-latest-tag", Severity: rules.SeverityHigh},
		{Rule: "other-rule", Severity: rules.SeverityMedium},
	}

	result := cfg.ApplySeverityOverrides(issues)
	if result[0].Severity != rules.SeverityCritical {
		t.Errorf("expected CRITICAL severity, got %q", result[0].Severity)
	}
	if result[1].Severity != rules.SeverityMedium {
		t.Errorf("expected MEDIUM severity to be unchanged, got %q", result[1].Severity)
	}
}
