package rules_test

import (
	"testing"

	"KubeSage/internal/analyzer/rules"
	"KubeSage/internal/manifest"
)

func deploymentWithProbes(readiness, liveness map[string]interface{}) manifest.ParsedManifest {
	c := map[string]interface{}{"name": "app", "image": "nginx:1.0"}
	if readiness != nil {
		c["readinessProbe"] = readiness
	}
	if liveness != nil {
		c["livenessProbe"] = liveness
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

func TestMissingReadinessProbe_Missing(t *testing.T) {
	r := &rules.MissingReadinessProbe{}
	issues := r.Check(ptr(deploymentWithProbes(nil, nil)))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
}

func TestMissingReadinessProbe_Present(t *testing.T) {
	r := &rules.MissingReadinessProbe{}
	probe := map[string]interface{}{"httpGet": map[string]interface{}{"path": "/", "port": 8080}}
	issues := r.Check(ptr(deploymentWithProbes(probe, nil)))
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %d", len(issues))
	}
}

func TestMissingLivenessProbe_Missing(t *testing.T) {
	r := &rules.MissingLivenessProbe{}
	issues := r.Check(ptr(deploymentWithProbes(nil, nil)))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
}

func TestMissingLivenessProbe_Present(t *testing.T) {
	r := &rules.MissingLivenessProbe{}
	probe := map[string]interface{}{"httpGet": map[string]interface{}{"path": "/", "port": 8080}}
	issues := r.Check(ptr(deploymentWithProbes(nil, probe)))
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %d", len(issues))
	}
}
