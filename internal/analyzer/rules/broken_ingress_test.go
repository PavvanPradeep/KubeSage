package rules_test

import (
	"testing"

	"KubeSage/internal/analyzer/rules"
	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
)

func ingressManifest(name, backendService string) manifest.ParsedManifest {
	return manifest.ParsedManifest{
		Kind:      "Ingress",
		Name:      name,
		Namespace: "default",
		Raw: map[string]interface{}{
			"spec": map[string]interface{}{
				"rules": []interface{}{
					map[string]interface{}{
						"http": map[string]interface{}{
							"paths": []interface{}{
								map[string]interface{}{
									"backend": map[string]interface{}{
										"service": map[string]interface{}{
											"name": backendService,
										},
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

func TestBrokenIngress_MissingService(t *testing.T) {
	ms := []manifest.ParsedManifest{
		ingressManifest("api-ing", "missing-svc"),
	}
	g := dependencygraph.BuildGraph(ms)
	r := &rules.BrokenIngress{Graph: g}
	issues := r.Check(ptr(ms[0]))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue for broken ingress, got %d", len(issues))
	}
	if issues[0].Rule != "broken-ingress" {
		t.Errorf("unexpected rule: %s", issues[0].Rule)
	}
}

func TestBrokenIngress_ServicePresent(t *testing.T) {
	ms := []manifest.ParsedManifest{
		ingressManifest("api-ing", "api-svc"),
		{Kind: "Service", Name: "api-svc", Namespace: "default", Raw: map[string]interface{}{}},
	}
	g := dependencygraph.BuildGraph(ms)
	r := &rules.BrokenIngress{Graph: g}
	issues := r.Check(ptr(ms[0]))
	if len(issues) != 0 {
		t.Errorf("expected no issues when Service is present, got %d", len(issues))
	}
}
