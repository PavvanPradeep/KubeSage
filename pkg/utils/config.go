package utils

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"KubeSage/pkg/rules"
	"sigs.k8s.io/yaml"
)

// Config holds all configurable KubeSage settings.
type Config struct {
	AI          AIConfig          `yaml:"ai"          json:"ai"`
	Rules       RulesConfig       `yaml:"rules"       json:"rules"`
	Remediation RemediationConfig `yaml:"remediation" json:"remediation"`
}

// AIConfig holds AI provider settings. The API key is never loaded from file.
type AIConfig struct {
	Provider string `yaml:"provider" json:"provider"`
	Model    string `yaml:"model"    json:"model"`
	BaseURL  string `yaml:"base_url" json:"base_url"`
}

// RulesConfig controls which rules run and at what severity.
type RulesConfig struct {
	Disabled         []string          `yaml:"disabled"          json:"disabled"`
	SeverityOverride map[string]string `yaml:"severity_override" json:"severity_override"`
}

// RemediationConfig controls retry and approval behaviour for the debug command.
type RemediationConfig struct {
	AutoApprove     bool `yaml:"auto_approve"     json:"auto_approve"`
	MaxRetries      int  `yaml:"max_retries"      json:"max_retries"`
	CooldownSeconds int  `yaml:"cooldown_seconds" json:"cooldown_seconds"`
}

// LoadConfig searches for .kubesage.yaml in the working directory then the home
// directory. Returns defaults if no file is found.
func LoadConfig() (*Config, error) {
	cfg := DefaultConfig()

	for _, p := range configSearchPaths() {
		data, err := os.ReadFile(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("reading config %s: %w", p, err)
		}
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing config %s: %w", p, err)
		}
		return cfg, nil
	}

	return cfg, nil
}

// DefaultConfig returns sensible built-in defaults.
func DefaultConfig() *Config {
	return &Config{
		AI: AIConfig{
			Provider: "openai",
			Model:    "gpt-4o",
		},
		Remediation: RemediationConfig{
			AutoApprove:     false,
			MaxRetries:      3,
			CooldownSeconds: 300,
		},
	}
}

// FilterIssues removes issues whose rule name appears in the disabled list.
func (c *Config) FilterIssues(issues []rules.Issue) []rules.Issue {
	if len(c.Rules.Disabled) == 0 {
		return issues
	}
	disabled := make(map[string]struct{}, len(c.Rules.Disabled))
	for _, r := range c.Rules.Disabled {
		disabled[r] = struct{}{}
	}
	filtered := make([]rules.Issue, 0, len(issues))
	for _, issue := range issues {
		if _, skip := disabled[issue.Rule]; !skip {
			filtered = append(filtered, issue)
		}
	}
	return filtered
}

// ApplySeverityOverrides replaces issue severities per the configured overrides map.
func (c *Config) ApplySeverityOverrides(issues []rules.Issue) []rules.Issue {
	if len(c.Rules.SeverityOverride) == 0 {
		return issues
	}
	for i, issue := range issues {
		if override, ok := c.Rules.SeverityOverride[issue.Rule]; ok {
			issues[i].Severity = rules.Severity(override)
		}
	}
	return issues
}

func configSearchPaths() []string {
	paths := []string{".kubesage.yaml"}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".kubesage.yaml"))
	}
	return paths
}
