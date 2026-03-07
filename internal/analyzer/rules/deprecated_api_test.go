package rules_test

import (
	"testing"

	"KubeSage/internal/analyzer/rules"
	"KubeSage/internal/manifest"
)

func TestDeprecatedAPI_Deprecated(t *testing.T) {
	r := &rules.DeprecatedAPI{}
	m := &manifest.ParsedManifest{
		APIVersion: "extensions/v1beta1",
		Kind:       "Deployment",
		Name:       "test",
		Raw:        map[string]interface{}{},
	}
	issues := r.Check(m)
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
	if issues[0].Rule != "deprecated-api" {
		t.Errorf("unexpected rule: %s", issues[0].Rule)
	}
}

func TestDeprecatedAPI_Current(t *testing.T) {
	r := &rules.DeprecatedAPI{}
	m := &manifest.ParsedManifest{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Name:       "test",
		Raw:        map[string]interface{}{},
	}
	issues := r.Check(m)
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %d", len(issues))
	}
}

func TestDeprecatedAPI_Ingress(t *testing.T) {
	r := &rules.DeprecatedAPI{}
	m := &manifest.ParsedManifest{
		APIVersion: "networking.k8s.io/v1beta1",
		Kind:       "Ingress",
		Name:       "test",
		Raw:        map[string]interface{}{},
	}
	issues := r.Check(m)
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
}
