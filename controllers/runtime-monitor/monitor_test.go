package runtimemonitor

import (
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// newTestMonitor creates a Monitor with a short cooldown and collects events.
func newTestMonitor(out *[]FailureEvent) *Monitor {
	return &Monitor{
		handler:   func(e FailureEvent) { *out = append(*out, e) },
		lastFired: make(map[string]time.Time),
		cooldown:  defaultCooldown,
	}
}

func TestDetectContainerFailure(t *testing.T) {
	tests := []struct {
		name      string
		cs        corev1.ContainerStatus
		wantState PodFailureState
	}{
		{
			name: "CrashLoopBackOff in waiting",
			cs: corev1.ContainerStatus{
				State: corev1.ContainerState{
					Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff", Message: "back-off"},
				},
			},
			wantState: CrashLoopBackOff,
		},
		{
			name: "ImagePullBackOff in waiting",
			cs: corev1.ContainerStatus{
				State: corev1.ContainerState{
					Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff"},
				},
			},
			wantState: ImagePullBackOff,
		},
		{
			name: "OOMKilled in current terminated state",
			cs: corev1.ContainerStatus{
				State: corev1.ContainerState{
					Terminated: &corev1.ContainerStateTerminated{Reason: "OOMKilled"},
				},
			},
			wantState: OOMKilled,
		},
		{
			name: "OOMKilled in last terminated state",
			cs: corev1.ContainerStatus{
				LastTerminationState: corev1.ContainerState{
					Terminated: &corev1.ContainerStateTerminated{Reason: "OOMKilled"},
				},
			},
			wantState: OOMKilled,
		},
		{
			name: "CreateContainerConfigError",
			cs: corev1.ContainerStatus{
				State: corev1.ContainerState{
					Waiting: &corev1.ContainerStateWaiting{Reason: "CreateContainerConfigError"},
				},
			},
			wantState: CreateContainerError,
		},
		{
			name:      "running container — no failure",
			cs:        corev1.ContainerStatus{},
			wantState: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state, _, _ := detectContainerFailure(tc.cs)
			if state != tc.wantState {
				t.Errorf("got %q, want %q", state, tc.wantState)
			}
		})
	}
}

func TestMonitor_HandlePodUpdate_CrashLoop(t *testing.T) {
	var fired []FailureEvent
	m := newTestMonitor(&fired)

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "api-pod", Namespace: "default"},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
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

	m.handlePodUpdate(pod)

	if len(fired) != 1 {
		t.Fatalf("expected 1 event, got %d", len(fired))
	}
	if fired[0].State != CrashLoopBackOff {
		t.Errorf("expected CrashLoopBackOff, got %s", fired[0].State)
	}
	if fired[0].PodName != "api-pod" {
		t.Errorf("expected pod name api-pod, got %s", fired[0].PodName)
	}
}

func TestMonitor_HandlePodUpdate_FailedScheduling(t *testing.T) {
	var fired []FailureEvent
	m := newTestMonitor(&fired)

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "db-pod", Namespace: "staging"},
		Status: corev1.PodStatus{
			Conditions: []corev1.PodCondition{
				{
					Type:    corev1.PodScheduled,
					Status:  corev1.ConditionFalse,
					Reason:  "Unschedulable",
					Message: "0/3 nodes are available: insufficient memory",
				},
			},
		},
	}

	m.handlePodUpdate(pod)

	if len(fired) != 1 {
		t.Fatalf("expected 1 event, got %d", len(fired))
	}
	if fired[0].State != FailedScheduling {
		t.Errorf("expected FailedScheduling, got %s", fired[0].State)
	}
}

func TestMonitor_Deduplication(t *testing.T) {
	var fired []FailureEvent
	m := newTestMonitor(&fired)
	// Use a longer cooldown so the second call is still within the window.
	m.cooldown = 10 * time.Minute

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "svc-pod", Namespace: "default"},
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"},
					},
				},
			},
		},
	}

	m.handlePodUpdate(pod)
	m.handlePodUpdate(pod) // second update within cooldown — should be suppressed

	if len(fired) != 1 {
		t.Errorf("dedup failed: expected 1 event, got %d", len(fired))
	}
}

func TestDetectEventFailure(t *testing.T) {
	tests := []struct {
		name      string
		event     *corev1.Event
		wantState PodFailureState
	}{
		{
			name:      "BackOff reason",
			event:     &corev1.Event{Reason: "BackOff"},
			wantState: CrashLoopBackOff,
		},
		{
			name:      "FailedScheduling reason",
			event:     &corev1.Event{Reason: "FailedScheduling"},
			wantState: FailedScheduling,
		},
		{
			name:      "Failed with imagepullbackoff in message",
			event:     &corev1.Event{Reason: "Failed", Message: "Error: ImagePullBackOff"},
			wantState: ImagePullBackOff,
		},
		{
			name:      "unrelated event",
			event:     &corev1.Event{Reason: "Scheduled"},
			wantState: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := detectEventFailure(tc.event); got != tc.wantState {
				t.Errorf("got %q, want %q", got, tc.wantState)
			}
		})
	}
}
