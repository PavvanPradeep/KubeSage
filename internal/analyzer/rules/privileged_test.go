package rules_test

import (
	"testing"

	"KubeSage/internal/analyzer/rules"
	"KubeSage/internal/manifest"
)

func deploymentWithSecCtx(sc map[string]interface{}) manifest.ParsedManifest {
	c := map[string]interface{}{"name": "app", "image": "nginx:1.0"}
	if sc != nil {
		c["securityContext"] = sc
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

func TestPrivilegedContainer_Privileged(t *testing.T) {
	r := &rules.PrivilegedContainer{}
	sc := map[string]interface{}{"privileged": true}
	issues := r.Check(ptr(deploymentWithSecCtx(sc)))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
}

func TestPrivilegedContainer_NotPrivileged(t *testing.T) {
	r := &rules.PrivilegedContainer{}
	sc := map[string]interface{}{"privileged": false}
	issues := r.Check(ptr(deploymentWithSecCtx(sc)))
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %d", len(issues))
	}
}

func TestPrivilegedContainer_NoSecCtx(t *testing.T) {
	r := &rules.PrivilegedContainer{}
	issues := r.Check(ptr(deploymentWithSecCtx(nil)))
	if len(issues) != 0 {
		t.Errorf("expected no issues for missing securityContext, got %d", len(issues))
	}
}
