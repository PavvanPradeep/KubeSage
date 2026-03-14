package remediation

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"

	"KubeSage/pkg/kube"
)

const logTailLines = 100

// DebugPod collects pod status, container logs, events, and node conditions then
// applies heuristic rules to produce a root-cause report.
func DebugPod(ctx context.Context, client *kube.Client, namespace, podName string) (*DebugReport, error) {
	pod, err := client.GetPod(ctx, namespace, podName)
	if err != nil {
		return nil, fmt.Errorf("get pod %s/%s: %w", namespace, podName, err)
	}

	logs := collectLogs(ctx, client, pod)
	events, err := client.ListEvents(ctx, namespace, "involvedObject.name="+podName)
	if err != nil {
		slog.Warn("could not fetch pod events", "pod", podName, "err", err)
	}

	var nodeConditions []corev1.NodeCondition
	if pod.Spec.NodeName != "" {
		node, err := client.GetNode(ctx, pod.Spec.NodeName)
		if err != nil {
			slog.Warn("could not fetch node", "node", pod.Spec.NodeName, "err", err)
		} else {
			nodeConditions = node.Status.Conditions
		}
	}

	return analyze(pod, logs, events, nodeConditions), nil
}

// collectLogs fetches the last logTailLines lines from each container.
// Log fetch errors are non-fatal — we log and continue.
func collectLogs(ctx context.Context, client *kube.Client, pod *corev1.Pod) map[string]string {
	logs := make(map[string]string)
	for _, c := range pod.Spec.Containers {
		raw, err := client.GetPodLogs(ctx, pod.Namespace, pod.Name, c.Name, logTailLines)
		if err != nil {
			slog.Warn("could not fetch container logs", "container", c.Name, "err", err)
			continue
		}
		logs[c.Name] = raw
	}
	return logs
}

// analyze applies heuristic rules to produce a DebugReport.
func analyze(
	pod *corev1.Pod,
	logs map[string]string,
	events []corev1.Event,
	nodeConditions []corev1.NodeCondition,
) *DebugReport {
	report := &DebugReport{
		PodName:   pod.Name,
		Namespace: pod.Namespace,
	}

	// Determine the dominant failure state from container statuses.
	for _, cs := range pod.Status.ContainerStatuses {
		switch {
		case isCrashLoop(cs):
			report.RootCause = "CrashLoopBackOff"
			addCrashLoopEvidence(report, cs, logs)
		case isImagePullBackOff(cs):
			report.RootCause = "ImagePullBackOff"
			addImagePullEvidence(report, cs, events)
		case isOOMKilled(cs):
			report.RootCause = "OOMKilled"
			addOOMEvidence(report, cs)
		case isCreateContainerError(cs):
			report.RootCause = "CreateContainerError"
			addCreateContainerEvidence(report, events)
		}
		if report.RootCause != "" {
			break
		}
	}

	// FailedScheduling shows up in pod conditions rather than container statuses.
	if report.RootCause == "" {
		for _, cond := range pod.Status.Conditions {
			if cond.Type == corev1.PodScheduled && cond.Status == corev1.ConditionFalse {
				report.RootCause = "FailedScheduling"
				addSchedulingEvidence(report, cond, nodeConditions)
				break
			}
		}
	}

	if report.RootCause == "" {
		report.RootCause = "Unknown"
		report.Evidence = append(report.Evidence, fmt.Sprintf("Pod phase: %s", pod.Status.Phase))
	}

	return report
}
func isCrashLoop(cs corev1.ContainerStatus) bool {
	// Check if currently in CrashLoopBackOff waiting state
	if cs.State.Waiting != nil && cs.State.Waiting.Reason == "CrashLoopBackOff" {
		return true
	}
	if cs.RestartCount > 0 {
		// Check if last termination was abnormal
		if t := cs.LastTerminationState.Terminated; t != nil {
			if t.ExitCode != 0 && t.Reason != "Error" {
				return true
			}
		}
		// Check if currently terminated with non-zero exit code
		if t := cs.State.Terminated; t != nil && t.ExitCode != 0 {
			return true
		}
	}
	return false
}

func isImagePullBackOff(cs corev1.ContainerStatus) bool {
	if cs.State.Waiting == nil {
		return false
	}
	r := cs.State.Waiting.Reason
	return r == "ImagePullBackOff" || r == "ErrImagePull"
}

func isOOMKilled(cs corev1.ContainerStatus) bool {
	if cs.State.Terminated != nil && cs.State.Terminated.Reason == "OOMKilled" {
		return true
	}
	return cs.LastTerminationState.Terminated != nil &&
		cs.LastTerminationState.Terminated.Reason == "OOMKilled"
}

func isCreateContainerError(cs corev1.ContainerStatus) bool {
	if cs.State.Waiting == nil {
		return false
	}
	r := cs.State.Waiting.Reason
	return r == "CreateContainerError" || r == "CreateContainerConfigError"
}

// ---- evidence builders ----

func addCrashLoopEvidence(report *DebugReport, cs corev1.ContainerStatus, logs map[string]string) {
	report.Evidence = append(report.Evidence,
		fmt.Sprintf("Container '%s' restart count: %d", cs.Name, cs.RestartCount),
	)

	// Scan logs for common crash patterns.
	if raw, ok := logs[cs.Name]; ok && raw != "" {
		lower := strings.ToLower(raw)
		for _, pattern := range []string{"connection refused", "oom", "segfault", "panic", "fatal"} {
			if strings.Contains(lower, pattern) {
				report.Evidence = append(report.Evidence,
					fmt.Sprintf("Log pattern detected: %q", pattern),
				)
			}
		}
		// Surface the last few log lines as evidence.
		lines := strings.Split(strings.TrimSpace(raw), "\n")
		if len(lines) > 5 {
			lines = lines[len(lines)-5:]
		}
		report.Evidence = append(report.Evidence, "Last log lines:")
		for _, l := range lines {
			report.Evidence = append(report.Evidence, "  "+l)
		}
	}

	report.Suggestions = append(report.Suggestions,
		"Review container logs for the root error",
		"Verify all required environment variables and config files are present",
		"Check downstream service connectivity (connection refused pattern)",
	)
}

func addImagePullEvidence(report *DebugReport, cs corev1.ContainerStatus, events []corev1.Event) {
	if cs.State.Waiting != nil {
		report.Evidence = append(report.Evidence, cs.State.Waiting.Message)
	}

	for _, ev := range events {
		if ev.Reason == "Failed" {
			lower := strings.ToLower(ev.Message)
			report.Evidence = append(report.Evidence, "Event: "+ev.Message)
			if strings.Contains(lower, "unauthorized") || strings.Contains(lower, "401") {
				report.Suggestions = append(report.Suggestions,
					"Image pull secret may be missing or expired — verify imagePullSecrets in pod spec",
				)
				return
			}
			if strings.Contains(lower, "not found") || strings.Contains(lower, "manifest unknown") {
				report.Suggestions = append(report.Suggestions,
					"Image tag not found in registry — verify image name and tag are correct",
				)
				return
			}
		}
	}

	report.Suggestions = append(report.Suggestions,
		"Verify the image name, tag, and registry credentials",
	)
}

func addOOMEvidence(report *DebugReport, cs corev1.ContainerStatus) {
	report.Evidence = append(report.Evidence,
		fmt.Sprintf("Container '%s' was OOMKilled (exit code 137)", cs.Name),
	)
	if t := cs.LastTerminationState.Terminated; t != nil {
		report.Evidence = append(report.Evidence,
			fmt.Sprintf("Last termination at: %s", t.FinishedAt.Format(time.RFC3339)),
		)
	}
	report.Evidence = append(report.Evidence,
		fmt.Sprintf("Container '%s' restart count: %d", cs.Name, cs.RestartCount),
	)
	report.Suggestions = append(report.Suggestions,
		"Increase the container memory limit in resources.limits.memory",
		"Profile the application for memory leaks",
	)
}

func addCreateContainerEvidence(report *DebugReport, events []corev1.Event) {
	for _, ev := range events {
		if ev.Reason == "Failed" || ev.Reason == "CreateContainerError" ||
			ev.Reason == "CreateContainerConfigError" {
			report.Evidence = append(report.Evidence, "Event: "+ev.Message)
			lower := strings.ToLower(ev.Message)
			if strings.Contains(lower, "secret") {
				report.Suggestions = append(report.Suggestions,
					"A referenced Secret does not exist — create it before deploying",
				)
			} else if strings.Contains(lower, "configmap") {
				report.Suggestions = append(report.Suggestions,
					"A referenced ConfigMap does not exist — create it before deploying",
				)
			}
		}
	}

	if len(report.Suggestions) == 0 {
		report.Suggestions = append(report.Suggestions,
			"Verify all referenced Secrets and ConfigMaps exist in the namespace",
		)
	}
}

func addSchedulingEvidence(
	report *DebugReport,
	cond corev1.PodCondition,
	nodeConditions []corev1.NodeCondition,
) {
	report.Evidence = append(report.Evidence, "Scheduling message: "+cond.Message)

	for _, nc := range nodeConditions {
		if nc.Status != corev1.ConditionTrue {
			report.Evidence = append(report.Evidence,
				fmt.Sprintf("Node condition not met: %s — %s", nc.Type, nc.Message),
			)
		}
	}

	lower := strings.ToLower(cond.Message)
	switch {
	case strings.Contains(lower, "insufficient memory") || strings.Contains(lower, "memory"):
		report.Suggestions = append(report.Suggestions,
			"Reduce memory requests or add nodes with more available memory",
		)
	case strings.Contains(lower, "insufficient cpu") || strings.Contains(lower, "cpu"):
		report.Suggestions = append(report.Suggestions,
			"Reduce CPU requests or add nodes with more available CPU",
		)
	case strings.Contains(lower, "taint") || strings.Contains(lower, "toleration"):
		report.Suggestions = append(report.Suggestions,
			"Add tolerations to the pod spec to match node taints",
		)
	case strings.Contains(lower, "affinity"):
		report.Suggestions = append(report.Suggestions,
			"Relax node affinity or anti-affinity rules",
		)
	default:
		report.Suggestions = append(report.Suggestions,
			"Review node capacity and scheduling constraints",
		)
	}
}
