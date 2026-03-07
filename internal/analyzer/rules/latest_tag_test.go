package rules_test

import (
	"testing"

	"KubeSage/internal/analyzer/rules"
	"KubeSage/internal/manifest"
)

func deploymentWith(image string) manifest.ParsedManifest {
	return manifest.ParsedManifest{
		Kind: "Deployment",
		Name: "test",
		Raw: map[string]interface{}{
			"spec": map[string]interface{}{
				"template": map[string]interface{}{
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{"name": "app", "image": image},
						},
					},
				},
			},
		},
	}
}

func TestNoLatestTag_Latest(t *testing.T) {
	r := &rules.NoLatestTag{}
	issues := r.Check(ptr(deploymentWith("nginx:latest")))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
	if issues[0].Rule != "no-latest-tag" {
		t.Errorf("unexpected rule name: %s", issues[0].Rule)
	}
}

func TestNoLatestTag_NoTag(t *testing.T) {
	r := &rules.NoLatestTag{}
	issues := r.Check(ptr(deploymentWith("nginx")))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
}

func TestNoLatestTag_PinnedVersion(t *testing.T) {
	r := &rules.NoLatestTag{}
	issues := r.Check(ptr(deploymentWith("nginx:1.25.3")))
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %d", len(issues))
	}
}

func ptr(m manifest.ParsedManifest) *manifest.ParsedManifest { return &m }
