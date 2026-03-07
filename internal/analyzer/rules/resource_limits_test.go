package rules_test

import (
	"testing"

	"KubeSage/internal/analyzer/rules"
	"KubeSage/internal/manifest"
)

func deploymentWithResources(res map[string]interface{}) manifest.ParsedManifest {
	c := map[string]interface{}{"name": "app", "image": "nginx:1.0"}
	if res != nil {
		c["resources"] = res
	}
	return manifest.ParsedManifest{
		Kind: "Deployment",
		Name: "test",
		Raw: map[string]interface{}{
			"spec": map[string]interface{}{
				"template": map[string]interface{}{
					"spec": map[string]interface{}{
						"containers": []interface{}{c},
					},
				},
			},
		},
	}
}

func TestMissingResourceLimits_NoResources(t *testing.T) {
	r := &rules.MissingResourceLimits{}
	issues := r.Check(ptr(deploymentWithResources(nil)))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
}

func TestMissingResourceLimits_MissingLimits(t *testing.T) {
	r := &rules.MissingResourceLimits{}
	res := map[string]interface{}{
		"requests": map[string]interface{}{"cpu": "100m"},
	}
	issues := r.Check(ptr(deploymentWithResources(res)))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
}

func TestMissingResourceLimits_Complete(t *testing.T) {
	r := &rules.MissingResourceLimits{}
	res := map[string]interface{}{
		"requests": map[string]interface{}{"cpu": "100m"},
		"limits":   map[string]interface{}{"cpu": "500m"},
	}
	issues := r.Check(ptr(deploymentWithResources(res)))
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %d", len(issues))
	}
}
