package rules_test

import (
	"testing"

	"KubeSage/internal/analyzer/rules"
	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
)

func deploymentWithImagePullSecret(name, secretName string) manifest.ParsedManifest {
	return manifest.ParsedManifest{
		Kind:      "Deployment",
		Name:      name,
		Namespace: "default",
		Raw: map[string]interface{}{
			"spec": map[string]interface{}{
				"template": map[string]interface{}{
					"spec": map[string]interface{}{
						"imagePullSecrets": []interface{}{
							map[string]interface{}{"name": secretName},
						},
						"containers": []interface{}{
							map[string]interface{}{"name": "app", "image": "app:1.0"},
						},
					},
				},
			},
		},
	}
}

func TestMissingSecret_Missing(t *testing.T) {
	ms := []manifest.ParsedManifest{
		deploymentWithImagePullSecret("app", "missing-secret"),
	}
	g := dependencygraph.BuildGraph(ms)
	r := &rules.MissingSecret{Graph: g}
	issues := r.Check(ptr(ms[0]))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue for missing Secret, got %d", len(issues))
	}
}

func TestMissingSecret_Present(t *testing.T) {
	ms := []manifest.ParsedManifest{
		deploymentWithImagePullSecret("app", "registry-secret"),
		{Kind: "Secret", Name: "registry-secret", Namespace: "default", Raw: map[string]interface{}{}},
	}
	g := dependencygraph.BuildGraph(ms)
	r := &rules.MissingSecret{Graph: g}
	issues := r.Check(ptr(ms[0]))
	if len(issues) != 0 {
		t.Errorf("expected no issues when Secret is present, got %d", len(issues))
	}
}
