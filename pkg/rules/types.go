package rules

import "KubeSage/internal/manifest"

type Severity string

const (
	SeverityLow      Severity = "LOW"
	SeverityMedium   Severity = "MEDIUM"
	SeverityHigh     Severity = "HIGH"
	SeverityCritical Severity = "CRITICAL"
)

// Issue represents a single problem found in a manifest.
type Issue struct {
	Rule       string   `json:"rule"`
	Severity   Severity `json:"severity"`
	Resource   string   `json:"resource,omitempty"`
	Field      string   `json:"field,omitempty"`
	Message    string   `json:"message,omitempty"`
	Suggestion string   `json:"suggestion,omitempty"`
}

// Rule is the interface every analysis rule must implement.
type Rule interface {
	Name() string
	Description() string
	Severity() Severity
	Check(m *manifest.ParsedManifest) []Issue
}
