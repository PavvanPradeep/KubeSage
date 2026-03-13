package remediation

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"KubeSage/pkg/kube"
)

func TestSuggestRemediation_OOMKilled(t *testing.T) {
	report := &DebugReport{
		PodName:   "worker-abc",
		Namespace: "prod",
		RootCause: "OOMKilled",
	}

	rems := SuggestRemediation(report)

	if len(rems) == 0 {
		t.Fatal("expected at least one remediation for OOMKilled")
	}

	// Only the safe restart action should be suggested; ActionPatchDeploy requires
	// caller-supplied deployment context and must not appear here.
	for _, r := range rems {
		if r.Action == ActionPatchDeploy {
			t.Error("ActionPatchDeploy must not appear in OOMKilled suggestions without deployment context")
		}
	}

	foundRestart := false
	for _, r := range rems {
		if r.Action == ActionRestartPod && r.Safe {
			foundRestart = true
		}
	}
	if !foundRestart {
		t.Error("expected a safe ActionRestartPod for OOMKilled")
	}
}

func TestRemediator_Cooldown(t *testing.T) {
	cfg := RemediationConfig{MaxRetries: 5, AutoApprove: true, CooldownSecs: 60}
	r := NewRemediator(cfg)

	target := "default/pod-cooldown"

	// First attempt passes and is recorded.
	if err := r.checkRetryLimit(target); err != nil {
		t.Fatalf("unexpected error on first attempt: %v", err)
	}
	r.recordAttempt(target)

	// Immediate second attempt should be blocked by cooldown.
	if err := r.checkRetryLimit(target); err == nil {
		t.Error("expected cooldown error on second immediate attempt")
	}
}

func TestSuggestRemediation_CrashLoopBackOff(t *testing.T) {
	report := &DebugReport{
		PodName:   "svc-pod",
		Namespace: "default",
		RootCause: "CrashLoopBackOff",
	}

	rems := SuggestRemediation(report)
	if len(rems) == 0 {
		t.Fatal("expected remediations for CrashLoopBackOff")
	}
	if rems[0].Action != ActionRestartPod {
		t.Errorf("expected ActionRestartPod, got %s", rems[0].Action)
	}
}

func TestRemediator_RetryLimit(t *testing.T) {
	cfg := RemediationConfig{MaxRetries: 2, AutoApprove: true, CooldownSecs: 0}
	rem := NewRemediator(cfg)

	target := "default/pod-xyz"

	// Exhaust the limit.
	for i := 0; i < cfg.MaxRetries; i++ {
		if err := rem.checkRetryLimit(target); err != nil {
			t.Fatalf("unexpected error on attempt %d: %v", i+1, err)
		}
		rem.recordAttempt(target)
	}

	// Next call should fail.
	if err := rem.checkRetryLimit(target); err == nil {
		t.Error("expected retry limit error but got nil")
	}
}

func TestRemediator_AutoApproveDisabled(t *testing.T) {
	cfg := RemediationConfig{MaxRetries: 3, AutoApprove: false}
	r := NewRemediator(cfg)

	cs := fake.NewSimpleClientset()
	client := kube.NewFromClientset(cs)

	err := r.ApplyRemediation(context.Background(), client, Remediation{
		Action: ActionRestartPod,
		Target: "default/pod-abc",
	})

	if err == nil {
		t.Error("expected error when auto-approve is disabled")
	}
}

func TestRemediator_ApplyRestartPod(t *testing.T) {
	cfg := RemediationConfig{MaxRetries: 3, AutoApprove: true}
	r := NewRemediator(cfg)

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "api-pod", Namespace: "default"},
	}
	cs := fake.NewSimpleClientset(pod)
	client := kube.NewFromClientset(cs)

	err := r.ApplyRemediation(context.Background(), client, Remediation{
		Action: ActionRestartPod,
		Target: "default/api-pod",
		Safe:   true,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Pod should have been deleted.
	_, getErr := cs.CoreV1().Pods("default").Get(context.Background(), "api-pod", metav1.GetOptions{})
	if getErr == nil {
		t.Error("expected pod to be deleted, but it still exists")
	}
}
