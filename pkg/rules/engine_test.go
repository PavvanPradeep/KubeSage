package rules_test

import (
	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
	"testing"
)

// mockRule is a test double that always returns a fixed issue.
type mockRule struct {
	name   string
	issues []rules.Issue
}

func (m *mockRule) Name() string                                  { return m.name }
func (m *mockRule) Description() string                           { return "mock rule" }
func (m *mockRule) Severity() rules.Severity                      { return rules.SeverityHigh }
func (m *mockRule) Check(_ *manifest.ParsedManifest) []rules.Issue { return m.issues }

func TestEngine_NoRules(t *testing.T) {
	e := rules.NewEngine()
	issues := e.Analyze([]manifest.ParsedManifest{{Kind: "Deployment", Name: "test"}})
	if len(issues) != 0 {
		t.Errorf("expected 0 issues with no rules, got %d", len(issues))
	}
}

func TestEngine_SingleRule_NoIssues(t *testing.T) {
	e := rules.NewEngine()
	e.Register(&mockRule{name: "test-rule", issues: nil})
	issues := e.Analyze([]manifest.ParsedManifest{{Kind: "Deployment", Name: "clean"}})
	if len(issues) != 0 {
		t.Errorf("expected 0 issues, got %d", len(issues))
	}
}

func TestEngine_SingleRule_WithIssues(t *testing.T) {
	e := rules.NewEngine()
	e.Register(&mockRule{
		name: "test-rule",
		issues: []rules.Issue{
			{Rule: "test-rule", Severity: rules.SeverityHigh, Message: "problem found"},
		},
	})

	manifests := []manifest.ParsedManifest{
		{Kind: "Deployment", Name: "a"},
		{Kind: "Service", Name: "b"},
	}
	issues := e.Analyze(manifests)
	// One issue per manifest.
	if len(issues) != 2 {
		t.Errorf("expected 2 issues (one per manifest), got %d", len(issues))
	}
}

func TestEngine_MultipleRules(t *testing.T) {
	e := rules.NewEngine()
	issue := rules.Issue{Rule: "r", Severity: rules.SeverityMedium, Message: "found"}
	e.Register(&mockRule{name: "r1", issues: []rules.Issue{issue}})
	e.Register(&mockRule{name: "r2", issues: []rules.Issue{issue}})

	manifests := []manifest.ParsedManifest{{Kind: "Deployment", Name: "x"}}
	issues := e.Analyze(manifests)
	if len(issues) != 2 {
		t.Errorf("expected 2 issues (one per rule), got %d", len(issues))
	}
}
