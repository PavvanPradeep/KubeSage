package runtimemonitor

import (
	"context"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/tools/cache"

	"KubeSage/pkg/kube"
)

const defaultCooldown = 2 * time.Minute

// Monitor watches a namespace for pod failure events using shared informers.
type Monitor struct {
	client    *kube.Client
	namespace string
	handler   EventHandler

	// dedup prevents the same pod+state from firing repeatedly within cooldown.
	dedupMu   sync.Mutex
	lastFired map[string]time.Time
	cooldown  time.Duration
}

// NewMonitor creates a Monitor for the given namespace.
func NewMonitor(client *kube.Client, namespace string, handler EventHandler) *Monitor {
	return &Monitor{
		client:    client,
		namespace: namespace,
		handler:   handler,
		lastFired: make(map[string]time.Time),
		cooldown:  defaultCooldown,
	}
}

// Start launches the informer factory and blocks until ctx is cancelled.
func (m *Monitor) Start(ctx context.Context) error {
	factory := informers.NewSharedInformerFactoryWithOptions(
		m.client.Clientset(),
		30*time.Second,
		informers.WithNamespace(m.namespace),
	)

	podInformer := factory.Core().V1().Pods().Informer()
	podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{ //nolint:errcheck
		AddFunc:    func(obj interface{}) { m.handlePodUpdate(obj) },
		UpdateFunc: func(_, obj interface{}) { m.handlePodUpdate(obj) },
	})

	eventInformer := factory.Core().V1().Events().Informer()
	eventInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{ //nolint:errcheck
		AddFunc:    func(obj interface{}) { m.handleEventObj(obj) },
		UpdateFunc: func(_, obj interface{}) { m.handleEventObj(obj) },
	})

	factory.Start(ctx.Done())

	if !cache.WaitForCacheSync(ctx.Done(), podInformer.HasSynced, eventInformer.HasSynced) {
		return ctx.Err()
	}

	<-ctx.Done()
	return ctx.Err()
}

// handlePodUpdate inspects container statuses on every pod add/update.
func (m *Monitor) handlePodUpdate(obj interface{}) {
	pod, ok := obj.(*corev1.Pod)
	if !ok {
		return
	}

	for _, cs := range pod.Status.ContainerStatuses {
		state, msg, containerID := detectContainerFailure(cs)
		if state == "" {
			continue
		}
		m.fire(FailureEvent{
			PodName:     pod.Name,
			Namespace:   pod.Namespace,
			State:       state,
			Message:     msg,
			Timestamp:   time.Now(),
			ContainerID: containerID,
		})
	}

	// FailedScheduling surfaces as a pod condition, not a container status.
	for _, cond := range pod.Status.Conditions {
		if cond.Type == corev1.PodScheduled &&
			cond.Status == corev1.ConditionFalse &&
			cond.Reason == "Unschedulable" {
			m.fire(FailureEvent{
				PodName:   pod.Name,
				Namespace: pod.Namespace,
				State:     FailedScheduling,
				Message:   cond.Message,
				Timestamp: time.Now(),
			})
		}
	}
}

// handleEventObj processes Kubernetes Events for pod failures not visible in
// container statuses (e.g. image pull failures reported before container starts).
func (m *Monitor) handleEventObj(obj interface{}) {
	event, ok := obj.(*corev1.Event)
	if !ok || event.InvolvedObject.Kind != "Pod" {
		return
	}

	state := detectEventFailure(event)
	if state == "" {
		return
	}

	ts := event.LastTimestamp.Time
	if ts.IsZero() {
		ts = time.Now()
	}

	m.fire(FailureEvent{
		PodName:   event.InvolvedObject.Name,
		Namespace: event.InvolvedObject.Namespace,
		State:     state,
		Message:   event.Message,
		Timestamp: ts,
	})
}

// detectContainerFailure maps a ContainerStatus to a known failure state.
func detectContainerFailure(cs corev1.ContainerStatus) (PodFailureState, string, string) {
	if w := cs.State.Waiting; w != nil {
		switch w.Reason {
		case "CrashLoopBackOff":
			return CrashLoopBackOff, w.Message, cs.ContainerID
		case "ImagePullBackOff", "ErrImagePull":
			return ImagePullBackOff, w.Message, cs.ContainerID
		case "CreateContainerConfigError", "CreateContainerError":
			return CreateContainerError, w.Message, cs.ContainerID
		}
	}

	// Check current terminated state.
	if t := cs.State.Terminated; t != nil && t.Reason == "OOMKilled" {
		return OOMKilled, "container OOMKilled", cs.ContainerID
	}
	// Also catch OOMKill from the last termination (pod is restarting).
	if t := cs.LastTerminationState.Terminated; t != nil && t.Reason == "OOMKilled" {
		return OOMKilled, "container OOMKilled (previous termination)", cs.ContainerID
	}

	return "", "", ""
}

// detectEventFailure maps a Kubernetes Event to a pod failure state.
func detectEventFailure(event *corev1.Event) PodFailureState {
	msg := strings.ToLower(event.Message)
	switch event.Reason {
	case "BackOff":
		return CrashLoopBackOff
	case "Failed":
		if strings.Contains(msg, "imagepullbackoff") || strings.Contains(msg, "errimagepull") {
			return ImagePullBackOff
		}
	case "FailedScheduling":
		return FailedScheduling
	case "CreateContainerError", "CreateContainerConfigError":
		return CreateContainerError
	}
	return ""
}

// fire deduplicates and dispatches a FailureEvent to the handler.
func (m *Monitor) fire(event FailureEvent) {
	key := event.Namespace + "/" + event.PodName + "/" + string(event.State)

	m.dedupMu.Lock()
	last, seen := m.lastFired[key]
	if seen && time.Since(last) < m.cooldown {
		m.dedupMu.Unlock()
		return
	}
	m.lastFired[key] = time.Now()
	m.dedupMu.Unlock()

	m.handler(event)
}
