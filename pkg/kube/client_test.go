package kube_test

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"KubeSage/pkg/kube"
)

func newTestClient(cs *fake.Clientset) *kube.Client {
	return kube.NewFromClientset(cs)
}

func TestGetNamespace(t *testing.T) {
	cs := fake.NewClientset(&corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "production"},
	})
	c := kube.NewFromClientset(cs)

	ns, err := c.GetNamespace(context.Background(), "production")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ns.Name != "production" {
		t.Errorf("expected namespace 'production', got %q", ns.Name)
	}
}

func TestGetNamespace_NotFound(t *testing.T) {
	cs := fake.NewClientset()
	c := kube.NewFromClientset(cs)
	_, err := c.GetNamespace(context.Background(), "missing")
	if err == nil {
		t.Error("expected error for missing namespace")
	}
}

func TestListNodes(t *testing.T) {
	cs := fake.NewClientset(
		&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node-1"}},
		&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "node-2"}},
	)
	c := kube.NewFromClientset(cs)

	nodes, err := c.ListNodes(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(nodes))
	}
}

func TestListPods(t *testing.T) {
	cs := fake.NewClientset(
		&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "pod-1", Namespace: "default"}},
	)
	c := kube.NewFromClientset(cs)

	pods, err := c.ListPods(context.Background(), "default", metav1.ListOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pods) != 1 {
		t.Errorf("expected 1 pod, got %d", len(pods))
	}
}
