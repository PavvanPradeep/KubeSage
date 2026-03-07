package analyzer_test

import (
	"testing"

	"KubeSage/internal/analyzer"
	"KubeSage/internal/manifest"
)

func TestNewDefaultAnalyzer_LatestTag(t *testing.T) {
	engine := analyzer.NewDefaultAnalyzer(nil)

	manifests := []manifest.ParsedManifest{
		{
			APIVersion: "apps/v1",
			Kind:       "Deployment",
			Name:       "nginx",
			Raw: map[string]interface{}{
				"spec": map[string]interface{}{
					"template": map[string]interface{}{
						"spec": map[string]interface{}{
							"containers": []interface{}{
								map[string]interface{}{
									"name":  "nginx",
									"image": "nginx:latest",
									"securityContext": map[string]interface{}{
										"runAsNonRoot": true,
										"runAsUser":    int64(1000),
									},
									"readinessProbe": map[string]interface{}{"httpGet": map[string]interface{}{"path": "/", "port": 80}},
									"livenessProbe":  map[string]interface{}{"httpGet": map[string]interface{}{"path": "/", "port": 80}},
									"resources": map[string]interface{}{
										"requests": map[string]interface{}{"cpu": "100m"},
										"limits":   map[string]interface{}{"cpu": "500m"},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	issues := engine.Analyze(manifests)

	found := false
	for _, issue := range issues {
		if issue.Rule == "no-latest-tag" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected no-latest-tag issue but none found")
	}
}

func TestNewDefaultAnalyzer_CleanManifest(t *testing.T) {
	engine := analyzer.NewDefaultAnalyzer(nil)

	manifests := []manifest.ParsedManifest{
		{
			APIVersion: "apps/v1",
			Kind:       "Deployment",
			Name:       "clean",
			Raw: map[string]interface{}{
				"spec": map[string]interface{}{
					"template": map[string]interface{}{
						"spec": map[string]interface{}{
							"containers": []interface{}{
								map[string]interface{}{
									"name":  "app",
									"image": "myapp:1.0.0",
									"securityContext": map[string]interface{}{
										"runAsNonRoot": true,
										"runAsUser":    int64(1000),
									},
									"readinessProbe": map[string]interface{}{"httpGet": map[string]interface{}{"path": "/", "port": 8080}},
									"livenessProbe":  map[string]interface{}{"httpGet": map[string]interface{}{"path": "/", "port": 8080}},
									"resources": map[string]interface{}{
										"requests": map[string]interface{}{"cpu": "100m", "memory": "128Mi"},
										"limits":   map[string]interface{}{"cpu": "500m", "memory": "256Mi"},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	issues := engine.Analyze(manifests)
	if len(issues) != 0 {
		t.Errorf("expected no issues for clean manifest, got %d: %+v", len(issues), issues)
	}
}
