package rules

import (
	"os"
	"path/filepath"
	"testing"

	"KubeSage/internal/manifest"
)

func TestLoadYAMLRules(t *testing.T) {
	dir := t.TempDir()
	ruleYAML := `
rule: test-no-latest
detect:
  field: spec.template.spec.containers[*].image
  pattern: ":latest$"
severity: HIGH
explanation: Image uses :latest tag
suggestion: Pin to a specific version
`
	path := filepath.Join(dir, "test_rule.yaml")
	if err := os.WriteFile(path, []byte(ruleYAML), 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := LoadYAMLRules(dir)
	if err != nil {
		t.Fatalf("LoadYAMLRules error: %v", err)
	}
	if len(loaded) != 1 {
		t.Fatalf("expected 1 rule, got %d", len(loaded))
	}

	r := loaded[0]
	if r.Name() != "test-no-latest" {
		t.Errorf("expected rule name 'test-no-latest', got %q", r.Name())
	}
	if r.Severity() != SeverityHigh {
		t.Errorf("expected HIGH severity, got %q", r.Severity())
	}
}

func TestYAMLRule_Check_Match(t *testing.T) {
	dir := t.TempDir()
	ruleYAML := `
rule: test-no-latest
detect:
  field: spec.template.spec.containers[*].image
  pattern: ":latest$"
severity: HIGH
explanation: Image uses :latest tag
suggestion: Pin to a specific version
`
	if err := os.WriteFile(filepath.Join(dir, "rule.yaml"), []byte(ruleYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, _ := LoadYAMLRules(dir)
	r := loaded[0]

	m := &manifest.ParsedManifest{
		Kind: "Deployment",
		Name: "test",
		Raw: map[string]interface{}{
			"spec": map[string]interface{}{
				"template": map[string]interface{}{
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{"image": "nginx:latest"},
						},
					},
				},
			},
		},
	}
	issues := r.Check(m)
	if len(issues) == 0 {
		t.Error("expected issue for :latest image, got none")
	}
}

func TestYAMLRule_Check_NoMatch(t *testing.T) {
	dir := t.TempDir()
	ruleYAML := `
rule: test-no-latest
detect:
  field: spec.template.spec.containers[*].image
  pattern: ":latest$"
severity: HIGH
explanation: Image uses :latest tag
suggestion: Pin to a specific version
`
	if err := os.WriteFile(filepath.Join(dir, "rule.yaml"), []byte(ruleYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, _ := LoadYAMLRules(dir)
	r := loaded[0]

	m := &manifest.ParsedManifest{
		Kind: "Deployment",
		Name: "test",
		Raw: map[string]interface{}{
			"spec": map[string]interface{}{
				"template": map[string]interface{}{
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{"image": "nginx:1.25.3"},
						},
					},
				},
			},
		},
	}
	issues := r.Check(m)
	if len(issues) != 0 {
		t.Errorf("expected no issues for pinned image, got %d", len(issues))
	}
}

func TestLoadYAMLRules_InvalidPattern(t *testing.T) {
	dir := t.TempDir()
	ruleYAML := `
rule: bad-rule
detect:
  field: spec.template.spec.containers[*].image
  pattern: "[invalid"
severity: HIGH
explanation: bad rule
`
	if err := os.WriteFile(filepath.Join(dir, "bad.yaml"), []byte(ruleYAML), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadYAMLRules(dir)
	if err == nil {
		t.Error("expected error for invalid regex pattern")
	}
}

func TestExtractFields_WildcardSlice(t *testing.T) {
	data := map[string]interface{}{
		"spec": map[string]interface{}{
			"template": map[string]interface{}{
				"spec": map[string]interface{}{
					"containers": []interface{}{
						map[string]interface{}{"image": "nginx:latest", "name": "app"},
						map[string]interface{}{"image": "redis:7.0", "name": "cache"},
					},
				},
			},
		},
	}

	parts := []string{"spec", "template", "spec", "containers[*]", "image"}
	values := extractFields(data, parts)

	if len(values) != 2 {
		t.Fatalf("expected 2 values, got %d: %v", len(values), values)
	}
	if values[0] != "nginx:latest" || values[1] != "redis:7.0" {
		t.Errorf("unexpected values: %v", values)
	}
}

func TestParseSeverity(t *testing.T) {
	cases := []struct {
		input string
		want  Severity
	}{
		{"LOW", SeverityLow},
		{"low", SeverityLow},
		{"HIGH", SeverityHigh},
		{"CRITICAL", SeverityCritical},
		{"MEDIUM", SeverityMedium},
		{"unknown", SeverityMedium},
	}
	for _, tc := range cases {
		if got := parseSeverity(tc.input); got != tc.want {
			t.Errorf("parseSeverity(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
