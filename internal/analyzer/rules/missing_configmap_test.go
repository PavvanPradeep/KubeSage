package rules_test

import (
	"testing"

	"KubeSage/internal/analyzer/rules"
	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
)

func deploymentWithEnvFrom(name, cmName string) manifest.ParsedManifest {
	return manifest.ParsedManifest{
		Kind:      "Deployment",
		Name:      name,
		Namespace: "default",
		Raw: map[string]interface{}{
			"spec": map[string]interface{}{
				"template": map[string]interface{}{
					"spec": map[string]interface{}{
						"containers": []interface{}{
							map[string]interface{}{
								"name":  "app",
								"image": "app:1.0",
								"envFrom": []interface{}{
									map[string]interface{}{
										"configMapRef": map[string]interface{}{"name": cmName},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

func TestMissingConfigMap_Missing(t *testing.T) {
	ms := []manifest.ParsedManifest{
		deploymentWithEnvFrom("app", "missing-config"),
	}
	g := dependencygraph.BuildGraph(ms)
	r := &rules.MissingConfigMap{Graph: g}
	issues := r.Check(ptr(ms[0]))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue for missing ConfigMap, got %d", len(issues))
	}
}

func TestMissingConfigMap_Present(t *testing.T) {
	ms := []manifest.ParsedManifest{
		deploymentWithEnvFrom("app", "app-config"),
		{Kind: "ConfigMap", Name: "app-config", Namespace: "default", Raw: map[string]interface{}{}},
	}
	g := dependencygraph.BuildGraph(ms)
	r := &rules.MissingConfigMap{Graph: g}
	issues := r.Check(ptr(ms[0]))
	if len(issues) != 0 {
		t.Errorf("expected no issues when ConfigMap is present, got %d", len(issues))
	}
}
