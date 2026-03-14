package main

import (
	"context"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes/fake"

	runtimemonitor "KubeSage/controllers/runtime-monitor"
	"KubeSage/pkg/kube"
	"KubeSage/pkg/utils"
)

func init() {
	globalCfg = utils.DefaultConfig()
}

func TestPodBelongsToDeployment_Matches(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "api-abc",
			Namespace: "default",
			Labels:    map[string]string{"app": "api", "env": "prod"},
		},
	}
	cs := fake.NewSimpleClientset(pod)
	client := kube.NewFromClientset(cs)
	selector := labels.Set{"app": "api"}

	if !podBelongsToDeployment(context.Background(), client, "default", "api-abc", selector) {
		t.Error("expected pod to match deployment selector")
	}
}

func TestPodBelongsToDeployment_NoMatch(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "other-pod",
			Namespace: "default",
			Labels:    map[string]string{"app": "worker"},
		},
	}
	cs := fake.NewSimpleClientset(pod)
	client := kube.NewFromClientset(cs)
	selector := labels.Set{"app": "api"}

	if podBelongsToDeployment(context.Background(), client, "default", "other-pod", selector) {
		t.Error("expected pod NOT to match deployment selector")
	}
}

func TestPodBelongsToDeployment_PodNotFound(t *testing.T) {
	cs := fake.NewSimpleClientset() // empty — pod does not exist
	client := kube.NewFromClientset(cs)
	selector := labels.Set{"app": "api"}

	// GetPod error → fail-open: return false, never panic.
	if podBelongsToDeployment(context.Background(), client, "default", "ghost-pod", selector) {
		t.Error("expected false when pod does not exist")
	}
}

func TestPodBelongsToDeployment_EmptySelector(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "some-pod",
			Namespace: "default",
			Labels:    map[string]string{"app": "api"},
		},
	}
	cs := fake.NewSimpleClientset(pod)
	client := kube.NewFromClientset(cs)

	// An empty selector matches everything.
	if !podBelongsToDeployment(context.Background(), client, "default", "some-pod", labels.Set{}) {
		t.Error("expected empty selector to match any pod")
	}
}

func TestWatchCmd_Flags(t *testing.T) {
	cmd := watchCmd()

	flags := []string{"namespace", "deployment", "kubeconfig", "remediate", "auto-remediate"}
	for _, f := range flags {
		if cmd.Flags().Lookup(f) == nil {
			t.Errorf("expected flag --%s to be defined", f)
		}
	}
}

func TestWatchCmd_DefaultNamespace(t *testing.T) {
	cmd := watchCmd()
	ns, err := cmd.Flags().GetString("namespace")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ns != "default" {
		t.Errorf("expected default namespace 'default', got %q", ns)
	}
}

func TestWatchCmd_DefaultDeploymentEmpty(t *testing.T) {
	cmd := watchCmd()
	dep, err := cmd.Flags().GetString("deployment")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dep != "" {
		t.Errorf("expected deployment flag default to be empty, got %q", dep)
	}
}

func TestWatchCmd_RemediateFlagsDefaultFalse(t *testing.T) {
	cmd := watchCmd()

	doRemediate, _ := cmd.Flags().GetBool("remediate")
	autoRemediate, _ := cmd.Flags().GetBool("auto-remediate")

	if doRemediate {
		t.Error("expected --remediate to default to false")
	}
	if autoRemediate {
		t.Error("expected --auto-remediate to default to false")
	}
}

func TestBuildWatchHandler_DeploymentFilter_SkipsNonMatchingPod(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "worker-pod",
			Namespace: "default",
			Labels:    map[string]string{"app": "worker"},
		},
	}
	cs := fake.NewSimpleClientset(pod)
	client := kube.NewFromClientset(cs)

	// Selector for "api", but the pod has label "worker".
	selector := labels.Set{"app": "api"}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	handler := buildWatchHandler(ctx, client, "api", selector, false, false)

	// Should return without panic; pod is filtered out by label mismatch.
	handler(runtimemonitor.FailureEvent{
		PodName:   "worker-pod",
		Namespace: "default",
		State:     runtimemonitor.CrashLoopBackOff,
		Timestamp: time.Now(),
	})
}

func TestBuildWatchHandler_NoFilter_RunsDebugOnExistingPod(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "api-pod",
			Namespace: "default",
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "api"}},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "api",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "CrashLoopBackOff",
							Message: "back-off restarting failed container",
						},
					},
				},
			},
		},
	}
	cs := fake.NewSimpleClientset(pod)
	client := kube.NewFromClientset(cs)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// No deployment filter (empty deployment and selector).
	handler := buildWatchHandler(ctx, client, "", labels.Set{}, false, false)

	// Should complete without panic; DebugPod will run against the fake client.
	handler(runtimemonitor.FailureEvent{
		PodName:   "api-pod",
		Namespace: "default",
		State:     runtimemonitor.CrashLoopBackOff,
		Timestamp: time.Now(),
	})
}

func TestBuildWatchHandler_NoFilter_MissingPodLogsWarning(t *testing.T) {
	cs := fake.NewSimpleClientset() // pod does not exist in fake cluster
	client := kube.NewFromClientset(cs)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	handler := buildWatchHandler(ctx, client, "", labels.Set{}, false, false)

	// DebugPod will fail (pod not found) → handler logs warning and returns cleanly.
	handler(runtimemonitor.FailureEvent{
		PodName:   "ghost-pod",
		Namespace: "default",
		State:     runtimemonitor.ImagePullBackOff,
		Timestamp: time.Now(),
	})
}

func TestBuildWatchHandler_ContextCancelled(t *testing.T) {
	cs := fake.NewSimpleClientset()
	client := kube.NewFromClientset(cs)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	handler := buildWatchHandler(ctx, client, "", labels.Set{}, false, false)

	// Should not panic even with a cancelled context.
	handler(runtimemonitor.FailureEvent{
		PodName:   "some-pod",
		Namespace: "default",
		State:     runtimemonitor.OOMKilled,
		Timestamp: time.Now(),
	})
}

func TestBuildWatchHandler_AllFailureStates(t *testing.T) {
	states := []runtimemonitor.PodFailureState{
		runtimemonitor.CrashLoopBackOff,
		runtimemonitor.ImagePullBackOff,
		runtimemonitor.OOMKilled,
		runtimemonitor.FailedScheduling,
		runtimemonitor.CreateContainerError,
	}

	for _, state := range states {
		state := state
		t.Run(string(state), func(t *testing.T) {
			cs := fake.NewSimpleClientset()
			client := kube.NewFromClientset(cs)

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			handler := buildWatchHandler(ctx, client, "", labels.Set{}, false, false)

			handler(runtimemonitor.FailureEvent{
				PodName:   "test-pod",
				Namespace: "default",
				State:     state,
				Timestamp: time.Now(),
			})
		})
	}
}
