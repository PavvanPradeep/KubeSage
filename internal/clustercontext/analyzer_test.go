package clustercontext_test

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"KubeSage/internal/clustercontext"
	"KubeSage/internal/manifest"
	"KubeSage/pkg/kube"
)

func TestAnalyzeClusterContext_NamespaceExists(t *testing.T) {
	cs := fake.NewClientset(
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "default"}},
		&corev1.Node{
			ObjectMeta: metav1.ObjectMeta{Name: "node-1"},
			Status: corev1.NodeStatus{
				Allocatable: corev1.ResourceList{
					corev1.ResourceCPU:    resource.MustParse("4"),
					corev1.ResourceMemory: resource.MustParse("8Gi"),
				},
			},
		},
	)
	client := kube.NewFromClientset(cs)

	manifests := []manifest.ParsedManifest{
		{Kind: "Deployment", Name: "app", Namespace: "default", Raw: map[string]interface{}{}},
	}

	analysis, err := clustercontext.AnalyzeClusterContext(context.Background(), client, manifests)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, c := range analysis.Checks {
		if c.Name == "namespace-exists" && c.Status == "pass" {
			found = true
		}
	}
	if !found {
		t.Error("expected namespace-exists to pass")
	}
}

func TestAnalyzeClusterContext_NamespaceMissing(t *testing.T) {
	cs := fake.NewClientset()
	client := kube.NewFromClientset(cs)

	manifests := []manifest.ParsedManifest{
		{Kind: "Deployment", Name: "app", Namespace: "production", Raw: map[string]interface{}{}},
	}

	analysis, err := clustercontext.AnalyzeClusterContext(context.Background(), client, manifests)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, c := range analysis.Checks {
		if c.Name == "namespace-exists" && c.Status == "fail" {
			found = true
		}
	}
	if !found {
		t.Error("expected namespace-exists to fail for missing namespace")
	}
}

func TestAnalyzeClusterContext_NodeCapacityExceeded(t *testing.T) {
	cs := fake.NewClientset(
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "default"}},
		&corev1.Node{
			ObjectMeta: metav1.ObjectMeta{Name: "node-1"},
			Status: corev1.NodeStatus{
				Allocatable: corev1.ResourceList{
					corev1.ResourceCPU:    resource.MustParse("4"),
					corev1.ResourceMemory: resource.MustParse("8Gi"),
				},
			},
		},
	)
	client := kube.NewFromClientset(cs)

	// Deployment requesting 16Gi — exceeds node max of 8Gi.
	manifests := []manifest.ParsedManifest{
		{
			Kind: "Deployment", Name: "bigapp", Namespace: "default",
			Raw: map[string]interface{}{
				"spec": map[string]interface{}{
					"template": map[string]interface{}{
						"spec": map[string]interface{}{
							"containers": []interface{}{
								map[string]interface{}{
									"name":  "app",
									"image": "app:1.0",
									"resources": map[string]interface{}{
										"requests": map[string]interface{}{
											"cpu":    "1",
											"memory": "16Gi",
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

	analysis, err := clustercontext.AnalyzeClusterContext(context.Background(), client, manifests)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, c := range analysis.Checks {
		if c.Name == "node-capacity" && c.Status == "fail" {
			found = true
		}
	}
	if !found {
		t.Error("expected node-capacity to fail for 16Gi request on 8Gi node")
	}
}

func TestAnalyzeClusterContext_MissingImagePullSecret(t *testing.T) {
	cs := fake.NewClientset(
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "default"}},
	)
	client := kube.NewFromClientset(cs)

	manifests := []manifest.ParsedManifest{
		{
			Kind: "Deployment", Name: "app", Namespace: "default",
			Raw: map[string]interface{}{
				"spec": map[string]interface{}{
					"template": map[string]interface{}{
						"spec": map[string]interface{}{
							"imagePullSecrets": []interface{}{
								map[string]interface{}{"name": "registry-creds"},
							},
							"containers": []interface{}{},
						},
					},
				},
			},
		},
	}

	analysis, err := clustercontext.AnalyzeClusterContext(context.Background(), client, manifests)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	found := false
	for _, c := range analysis.Checks {
		if c.Name == "image-pull-secrets" && c.Status == "fail" {
			found = true
		}
	}
	if !found {
		t.Error("expected image-pull-secrets to fail for missing secret")
	}
}
