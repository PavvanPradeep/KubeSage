package dependencygraph_test

import (
	"testing"

	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
)

func TestGraph_AddNode(t *testing.T) {
	g := dependencygraph.NewGraph()
	n := dependencygraph.Node{Kind: "Deployment", Name: "app", Namespace: "default"}
	g.AddNode(n)
	nodes := g.Nodes()
	if len(nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(nodes))
	}
}

func TestGraph_GetDependencies(t *testing.T) {
	g := dependencygraph.NewGraph()
	svc := dependencygraph.Node{Kind: "Service", Name: "svc", Namespace: "default"}
	dep := dependencygraph.Node{Kind: "Deployment", Name: "app", Namespace: "default"}
	g.AddNode(svc)
	g.AddNode(dep)
	g.AddEdge(dependencygraph.Edge{From: svc, To: dep, Type: dependencygraph.EdgeSelects})

	edges := g.GetDependencies(svc)
	if len(edges) != 1 {
		t.Fatalf("expected 1 dependency, got %d", len(edges))
	}
	if edges[0].To != dep {
		t.Errorf("unexpected target node: %+v", edges[0].To)
	}
}

func TestGraph_GetDependents(t *testing.T) {
	g := dependencygraph.NewGraph()
	svc := dependencygraph.Node{Kind: "Service", Name: "svc", Namespace: "default"}
	dep := dependencygraph.Node{Kind: "Deployment", Name: "app", Namespace: "default"}
	g.AddNode(svc)
	g.AddNode(dep)
	g.AddEdge(dependencygraph.Edge{From: svc, To: dep, Type: dependencygraph.EdgeSelects})

	dependents := g.GetDependents(dep)
	if len(dependents) != 1 {
		t.Fatalf("expected 1 dependent, got %d", len(dependents))
	}
	if dependents[0].From != svc {
		t.Errorf("unexpected source node: %+v", dependents[0].From)
	}
}

func TestGraph_FindBrokenEdges_BrokenTarget(t *testing.T) {
	g := dependencygraph.NewGraph()
	svc := dependencygraph.Node{Kind: "Service", Name: "svc", Namespace: "default"}
	dep := dependencygraph.Node{Kind: "Deployment", Name: "missing", Namespace: "default"}
	g.AddNode(svc)
	// dep is NOT added as a node — simulates a missing manifest
	g.AddEdge(dependencygraph.Edge{From: svc, To: dep, Type: dependencygraph.EdgeSelects})

	broken := g.FindBrokenEdges()
	if len(broken) != 1 {
		t.Fatalf("expected 1 broken edge, got %d", len(broken))
	}
}

func TestGraph_FindBrokenEdges_NoBroken(t *testing.T) {
	g := dependencygraph.NewGraph()
	svc := dependencygraph.Node{Kind: "Service", Name: "svc", Namespace: "default"}
	dep := dependencygraph.Node{Kind: "Deployment", Name: "app", Namespace: "default"}
	g.AddNode(svc)
	g.AddNode(dep)
	g.AddEdge(dependencygraph.Edge{From: svc, To: dep, Type: dependencygraph.EdgeSelects})

	broken := g.FindBrokenEdges()
	if len(broken) != 0 {
		t.Errorf("expected no broken edges, got %d", len(broken))
	}
}

// --- Builder integration tests ---

func manifests() []manifest.ParsedManifest {
	return []manifest.ParsedManifest{
		{
			Kind: "Deployment", Name: "api", Namespace: "default",
			Raw: map[string]interface{}{
				"spec": map[string]interface{}{
					"template": map[string]interface{}{
						"metadata": map[string]interface{}{
							"labels": map[string]interface{}{"app": "api"},
						},
						"spec": map[string]interface{}{
							"containers": []interface{}{
								map[string]interface{}{"name": "api", "image": "api:1.0"},
							},
						},
					},
				},
			},
		},
		{
			Kind: "Service", Name: "api-svc", Namespace: "default",
			Raw: map[string]interface{}{
				"spec": map[string]interface{}{
					"selector": map[string]interface{}{"app": "api"},
				},
			},
		},
		{
			Kind: "Ingress", Name: "api-ing", Namespace: "default",
			Raw: map[string]interface{}{
				"spec": map[string]interface{}{
					"rules": []interface{}{
						map[string]interface{}{
							"http": map[string]interface{}{
								"paths": []interface{}{
									map[string]interface{}{
										"backend": map[string]interface{}{
											"service": map[string]interface{}{
												"name": "api-svc",
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			Kind: "ConfigMap", Name: "api-config", Namespace: "default",
			Raw: map[string]interface{}{},
		},
	}
}

func TestBuildGraph_ServiceSelectsDeployment(t *testing.T) {
	g := dependencygraph.BuildGraph(manifests())
	svc := dependencygraph.Node{Kind: "Service", Name: "api-svc", Namespace: "default"}
	deps := g.GetDependencies(svc)
	if len(deps) == 0 {
		t.Fatal("expected Service to have dependencies (selects Deployment)")
	}
	found := false
	for _, e := range deps {
		if e.To.Kind == "Deployment" && e.To.Name == "api" {
			found = true
		}
	}
	if !found {
		t.Error("expected Service->Deployment edge not found")
	}
}

func TestBuildGraph_IngressToService(t *testing.T) {
	g := dependencygraph.BuildGraph(manifests())
	ing := dependencygraph.Node{Kind: "Ingress", Name: "api-ing", Namespace: "default"}
	deps := g.GetDependencies(ing)
	found := false
	for _, e := range deps {
		if e.To.Kind == "Service" && e.To.Name == "api-svc" {
			found = true
		}
	}
	if !found {
		t.Error("expected Ingress->Service edge not found")
	}
}

func TestBuildGraph_BrokenServiceSelector(t *testing.T) {
	// Service with selector that matches no deployment
	ms := []manifest.ParsedManifest{
		{
			Kind: "Service", Name: "orphan-svc", Namespace: "default",
			Raw: map[string]interface{}{
				"spec": map[string]interface{}{
					"selector": map[string]interface{}{"app": "nonexistent"},
				},
			},
		},
		{
			Kind: "Deployment", Name: "other", Namespace: "default",
			Raw: map[string]interface{}{
				"spec": map[string]interface{}{
					"template": map[string]interface{}{
						"metadata": map[string]interface{}{
							"labels": map[string]interface{}{"app": "other"},
						},
						"spec": map[string]interface{}{
							"containers": []interface{}{},
						},
					},
				},
			},
		},
	}
	g := dependencygraph.BuildGraph(ms)
	// The Service has no matching Deployment, so no edges should exist from it
	svc := dependencygraph.Node{Kind: "Service", Name: "orphan-svc", Namespace: "default"}
	deps := g.GetDependencies(svc)
	if len(deps) != 0 {
		t.Errorf("expected 0 edges from orphaned Service, got %d", len(deps))
	}
}

func TestBuildGraph_DeploymentConfigMapRef(t *testing.T) {
	ms := []manifest.ParsedManifest{
		{
			Kind: "Deployment", Name: "app", Namespace: "default",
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
											"configMapRef": map[string]interface{}{"name": "app-config"},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		{Kind: "ConfigMap", Name: "app-config", Namespace: "default", Raw: map[string]interface{}{}},
	}
	g := dependencygraph.BuildGraph(ms)
	dep := dependencygraph.Node{Kind: "Deployment", Name: "app", Namespace: "default"}
	edges := g.GetDependencies(dep)
	found := false
	for _, e := range edges {
		if e.To.Kind == "ConfigMap" && e.To.Name == "app-config" {
			found = true
		}
	}
	if !found {
		t.Error("expected Deployment->ConfigMap edge not found")
	}
	if broken := g.FindBrokenEdges(); len(broken) != 0 {
		t.Errorf("expected no broken edges, got %d", len(broken))
	}
}

func TestBuildGraph_MissingConfigMapBrokenEdge(t *testing.T) {
	ms := []manifest.ParsedManifest{
		{
			Kind: "Deployment", Name: "app", Namespace: "default",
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
											"configMapRef": map[string]interface{}{"name": "missing-config"},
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
	g := dependencygraph.BuildGraph(ms)
	broken := g.FindBrokenEdges()
	if len(broken) == 0 {
		t.Error("expected broken edge for missing ConfigMap")
	}
}
