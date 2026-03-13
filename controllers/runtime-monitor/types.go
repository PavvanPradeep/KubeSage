package runtimemonitor

import "time"

// PodFailureState enumerates the runtime failure modes we detect.
type PodFailureState string

const (
	CrashLoopBackOff     PodFailureState = "CrashLoopBackOff"
	ImagePullBackOff     PodFailureState = "ImagePullBackOff"
	OOMKilled            PodFailureState = "OOMKilled"
	FailedScheduling     PodFailureState = "FailedScheduling"
	CreateContainerError PodFailureState = "CreateContainerError"
)

// FailureEvent is emitted by the Monitor whenever a pod enters a failure state.
type FailureEvent struct {
	PodName     string
	Namespace   string
	State       PodFailureState
	Message     string
	Timestamp   time.Time
	ContainerID string
}

// EventHandler is the callback invoked when a FailureEvent is detected.
type EventHandler func(event FailureEvent)
