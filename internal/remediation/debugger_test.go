package remediation

import (
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestAnalyze_CrashLoopBackOff_ConnectionRefused(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "api-abc", Namespace: "default"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "api"}},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name:         "api",
					RestartCount: 5,
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "CrashLoopBackOff",
							Message: "back-off 5m restarting failed container",
						},
					},
				},
			},
		},
	}

	logs := map[string]string{
		"api": "2024-01-01T00:00:00Z INFO starting\n" +
			"2024-01-01T00:00:01Z ERROR dial tcp 10.0.0.1:5432: connection refused\n",
	}

	report := analyze(pod, logs, nil, nil)

	if report.RootCause != "CrashLoopBackOff" {
		t.Errorf("expected RootCause CrashLoopBackOff, got %s", report.RootCause)
	}

	foundPattern := false
	for _, e := range report.Evidence {
		if strings.Contains(e, "connection refused") {
			foundPattern = true
		}
	}
	if !foundPattern {
		t.Error("expected 'connection refused' pattern in evidence")
	}
}

func TestAnalyze_OOMKilled(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "worker-xyz", Namespace: "prod"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "worker"}},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "worker",
					State: corev1.ContainerState{
						Terminated: &corev1.ContainerStateTerminated{
							Reason:   "OOMKilled",
							ExitCode: 137,
						},
					},
				},
			},
		},
	}

	report := analyze(pod, nil, nil, nil)

	if report.RootCause != "OOMKilled" {
		t.Errorf("expected OOMKilled, got %s", report.RootCause)
	}

	foundMemSuggestion := false
	for _, s := range report.Suggestions {
		if strings.Contains(s, "memory limit") {
			foundMemSuggestion = true
		}
	}
	if !foundMemSuggestion {
		t.Error("expected memory limit suggestion for OOMKilled pod")
	}
}

func TestAnalyze_ImagePullBackOff_AuthError(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "svc-pod", Namespace: "default"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "svc"}},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "svc",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason:  "ImagePullBackOff",
							Message: "Back-off pulling image",
						},
					},
				},
			},
		},
	}

	events := []corev1.Event{
		{Reason: "Failed", Message: "Failed to pull image: 401 Unauthorized"},
	}

	report := analyze(pod, nil, events, nil)

	if report.RootCause != "ImagePullBackOff" {
		t.Errorf("expected ImagePullBackOff, got %s", report.RootCause)
	}

	foundAuthSuggestion := false
	for _, s := range report.Suggestions {
		if strings.Contains(s, "imagePullSecrets") {
			foundAuthSuggestion = true
		}
	}
	if !foundAuthSuggestion {
		t.Error("expected imagePullSecrets suggestion for auth failure")
	}
}

func TestAnalyze_FailedScheduling_Memory(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "db-pod", Namespace: "staging"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "db"}},
		},
		Status: corev1.PodStatus{
			Conditions: []corev1.PodCondition{
				{
					Type:    corev1.PodScheduled,
					Status:  corev1.ConditionFalse,
					Reason:  "Unschedulable",
					Message: "0/3 nodes available: insufficient memory",
				},
			},
		},
	}

	report := analyze(pod, nil, nil, nil)

	if report.RootCause != "FailedScheduling" {
		t.Errorf("expected FailedScheduling, got %s", report.RootCause)
	}
	if len(report.Suggestions) == 0 {
		t.Error("expected at least one suggestion for FailedScheduling")
	}
}

func TestAnalyze_CreateContainerError_MissingSecret(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "fe-pod", Namespace: "default"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "fe"}},
		},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "fe",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason: "CreateContainerConfigError",
						},
					},
				},
			},
		},
	}

	events := []corev1.Event{
		{Reason: "CreateContainerConfigError", Message: "secret \"api-key\" not found"},
	}

	report := analyze(pod, nil, events, nil)

	if report.RootCause != "CreateContainerError" {
		t.Errorf("expected CreateContainerError, got %s", report.RootCause)
	}

	foundSecretSuggestion := false
	for _, s := range report.Suggestions {
		if strings.Contains(strings.ToLower(s), "secret") {
			foundSecretSuggestion = true
		}
	}
	if !foundSecretSuggestion {
		t.Error("expected Secret suggestion for CreateContainerConfigError")
	}
}
