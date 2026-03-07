package rules_test

import (
	"testing"

	"KubeSage/internal/analyzer/rules"
	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
)

func serviceManifest(name string, selector map[string]interface{}) manifest.ParsedManifest {
	return manifest.ParsedManifest{
		Kind:      "Service",
		Name:      name,
		Namespace: "default",
		Raw: map[string]interface{}{
			"spec": map[string]interface{}{
				"selector": selector,
			},
		},
	}
}

func deploymentManifest(name string, labels map[string]interface{}) manifest.ParsedManifest {
	return manifest.ParsedManifest{
		Kind:      "Deployment",
		Name:      name,
		Namespace: "default",
		Raw: map[string]interface{}{
			"spec": map[string]interface{}{
				"template": map[string]interface{}{
					"metadata": map[string]interface{}{"labels": labels},
					"spec":     map[string]interface{}{"containers": []interface{}{}},
				},
			},
		},
	}
}

func TestSelectorMismatch_NoMatch(t *testing.T) {
	ms := []manifest.ParsedManifest{
		serviceManifest("svc", map[string]interface{}{"app": "api"}),
		deploymentManifest("other", map[string]interface{}{"app": "other"}),
	}
	g := dependencygraph.BuildGraph(ms)
	r := &rules.SelectorMismatch{Graph: g}
	issues := r.Check(ptr(ms[0]))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue for selector mismatch, got %d", len(issues))
	}
	if issues[0].Rule != "selector-mismatch" {
		t.Errorf("unexpected rule: %s", issues[0].Rule)
	}
}

func TestSelectorMismatch_Match(t *testing.T) {
	ms := []manifest.ParsedManifest{
		serviceManifest("svc", map[string]interface{}{"app": "api"}),
		deploymentManifest("api", map[string]interface{}{"app": "api"}),
	}
	g := dependencygraph.BuildGraph(ms)
	r := &rules.SelectorMismatch{Graph: g}
	issues := r.Check(ptr(ms[0]))
	if len(issues) != 0 {
		t.Errorf("expected no issues when selector matches, got %d", len(issues))
	}
}

func TestSelectorMismatch_NilGraph(t *testing.T) {
	r := &rules.SelectorMismatch{Graph: nil}
	issues := r.Check(ptr(serviceManifest("svc", map[string]interface{}{"app": "api"})))
	if len(issues) != 0 {
		t.Errorf("expected no issues with nil graph, got %d", len(issues))
	}
}
