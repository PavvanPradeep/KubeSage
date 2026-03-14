package remediation

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"KubeSage/pkg/kube"
)

// Remediator maps debug reports to actions and enforces retry/cooldown limits.
type Remediator struct {
	config RemediationConfig

	mu      sync.Mutex
	retries map[string]*retryRecord // keyed by "namespace/name"
}

// NewRemediator creates a Remediator with the given configuration.
func NewRemediator(cfg RemediationConfig) *Remediator {
	return &Remediator{
		config:  cfg,
		retries: make(map[string]*retryRecord),
	}
}

// SuggestRemediation maps a DebugReport to a list of possible actions.
func SuggestRemediation(report *DebugReport) []Remediation {
	target := report.Namespace + "/" + report.PodName

	switch report.RootCause {
	case "CrashLoopBackOff":
		// Suggest multiple remediations for crash loop back off
		rems := []Remediation{
			{
				Action:      ActionRestartPod,
				Target:      target,
				Description: "Delete the pod so Kubernetes recreates it (may fix transient errors)",
				Safe:        true,
			},
		}
		
		// Check evidence for specific issues
		for _, evidence := range report.Evidence {
			if strings.Contains(strings.ToLower(evidence), "connection refused") {
				rems = append(rems, Remediation{
					Action:      ActionRestartPod,
					Target:      target,
					Description: "Restart pod and check downstream service connectivity",
					Safe:        true,
				})
			}
			if strings.Contains(strings.ToLower(evidence), "panic") || strings.Contains(strings.ToLower(evidence), "fatal") {
				rems = append(rems, Remediation{
					Action:      ActionManualIntervention,
					Target:      target,
					Description: "Application error detected in logs - fix the application code",
					Safe:        false,
				})
			}
		}
		
		return rems

	case "OOMKilled":
		// For OOMKilled, suggest both restart and memory limit increase
		rems := []Remediation{
			{
				Action:      ActionRestartPod,
				Target:      target,
				Description: "Restart the pod to temporarily recover service",
				Safe:        true,
			},
			{
				Action:      ActionManualIntervention,
				Target:      target,
				Description: "Increase memory limits in deployment resources.limits.memory",
				Safe:        false,
			},
			{
				Action:      ActionActionProfile,
				Target:      target,
				Description: "Profile application for memory leaks",
				Safe:        false,
			},
		}
		return rems

	case "ImagePullBackOff":
		// For ImagePullBackOff, suggest different remediations based on evidence
		rems := []Remediation{
			{
				Action:      ActionManualIntervention,
				Target:      target,
				Description: "Verify and fix the image name and tag in deployment spec",
				Safe:        false,
			},
		}
		
		// Check evidence for auth vs not found
		for _, evidence := range report.Evidence {
			lower := strings.ToLower(evidence)
			if strings.Contains(lower, "unauthorized") || strings.Contains(lower, "401") || strings.Contains(lower, "denied") {
				rems = append(rems, Remediation{
					Action:      ActionManualIntervention,
					Target:      target,
					Description: "Add or update imagePullSecret with valid registry credentials",
					Safe:        false,
				})
			}
			if strings.Contains(lower, "not found") || strings.Contains(lower, "manifest unknown") {
				rems = append(rems, Remediation{
					Action:      ActionManualIntervention,
					Target:      target,
					Description: "Push the image to the registry or use a valid image tag",
					Safe:        false,
				})
			}
		}
		
		// Only suggest recreate if evidence suggests it might work
		if len(rems) == 1 {
			rems = append(rems, Remediation{
				Action:      ActionRecreatePod,
				Target:      target,
				Description: "Recreate pod after fixing the image reference or credentials",
				Safe:        false,
			})
		}
		
		return rems

	case "FailedScheduling":
		// For FailedScheduling, suggest various remediations based on evidence
		rems := []Remediation{
			{
				Action:      ActionManualIntervention,
				Target:      target,
				Description: "Review scheduling constraints and node resources",
				Safe:        false,
			},
		}
		
		// Check evidence for specific resource issues
		for _, evidence := range report.Evidence {
			lower := strings.ToLower(evidence)
			if strings.Contains(lower, "insufficient memory") {
				rems = append(rems, Remediation{
					Action:      ActionManualIntervention,
					Target:      target,
					Description: "Reduce memory requests or add nodes with more available memory",
					Safe:        false,
				})
			}
			if strings.Contains(lower, "insufficient cpu") {
				rems = append(rems, Remediation{
					Action:      ActionManualIntervention,
					Target:      target,
					Description: "Reduce CPU requests or add nodes with more available CPU",
					Safe:        false,
				})
			}
			if strings.Contains(lower, "taint") || strings.Contains(lower, "toleration") {
				rems = append(rems, Remediation{
					Action:      ActionManualIntervention,
					Target:      target,
					Description: "Add tolerations to the pod spec to match node taints",
					Safe:        false,
				})
			}
			if strings.Contains(lower, "affinity") {
				rems = append(rems, Remediation{
					Action:      ActionManualIntervention,
					Target:      target,
					Description: "Relax node affinity or anti-affinity rules",
					Safe:        false,
				})
			}
		}
		
		return rems

	case "CreateContainerError":
		// For CreateContainerError, suggest different remediations based on evidence
		rems := []Remediation{
			{
				Action:      ActionManualIntervention,
				Target:      target,
				Description: "Create missing Secrets or ConfigMaps referenced in pod spec",
				Safe:        false,
			},
		}
		
		// Check evidence for specific missing resources
		for _, evidence := range report.Evidence {
			lower := strings.ToLower(evidence)
			if strings.Contains(lower, "secret") {
				rems = append(rems, Remediation{
					Action:      ActionManualIntervention,
					Target:      target,
					Description: "Create the missing Secret referenced in the pod spec",
					Safe:        false,
				})
			}
			if strings.Contains(lower, "configmap") {
				rems = append(rems, Remediation{
					Action:      ActionManualIntervention,
					Target:      target,
					Description: "Create the missing ConfigMap referenced in the pod spec",
					Safe:        false,
				})
			}
		}
		
		// Only suggest recreate if it might help after creating missing resources
		rems = append(rems, Remediation{
			Action:      ActionRecreatePod,
			Target:      target,
			Description: "Recreate pod after ensuring all referenced Secrets/ConfigMaps exist",
			Safe:        false,
		})
		
		return rems
	}

	// Unknown root cause - provide general suggestions
	return []Remediation{
		{
			Action:      ActionManualIntervention,
			Target:      target,
			Description: "Review pod logs and events for more information",
			Safe:        false,
		},
	}
}

// ApplyRemediation executes a Remediation against the cluster.
// Returns an error if AutoApprove is false or retry limits are exceeded.
func (r *Remediator) ApplyRemediation(ctx context.Context, client *kube.Client, rem Remediation) error {
	if !r.config.AutoApprove {
		return fmt.Errorf("auto-approve is disabled; apply manually")
	}

	if err := r.checkRetryLimit(rem.Target); err != nil {
		return err
	}

	slog.Info("applying remediation", "action", rem.Action, "target", rem.Target)

	if err := r.execute(ctx, client, rem); err != nil {
		return err
	}

	r.recordAttempt(rem.Target)
	return nil
}

// execute dispatches the action to the appropriate kube operation.
func (r *Remediator) execute(ctx context.Context, client *kube.Client, rem Remediation) error {
	namespace, name, err := splitTarget(rem.Target)
	if err != nil {
		return err
	}

	switch rem.Action {
	case ActionRestartPod, ActionRecreatePod:
		slog.Info("deleting pod", "namespace", namespace, "pod", name)
		return client.DeletePod(ctx, namespace, name)

	case ActionScaleUp:
		replicasStr := rem.Params["replicas"]
		if replicasStr == "" {
			replicasStr = "1"
		}
		count, err := strconv.Atoi(replicasStr)
		if err != nil {
			return fmt.Errorf("invalid replicas param %q: %w", replicasStr, err)
		}
		deployName := rem.Params["deploy"]
		if deployName == "" {
			return fmt.Errorf("scale_up requires Params[\"deploy\"]")
		}
		slog.Info("scaling deployment", "namespace", namespace, "deploy", deployName, "replicas", count)
		return client.ScaleDeployment(ctx, namespace, deployName, int32(count))

	case ActionPatchDeploy:
		patch := rem.Params["patch"]
		if patch == "" {
			return fmt.Errorf("patch_deployment requires Params[\"patch\"]")
		}
		deployName := rem.Params["deploy"]
		if deployName == "" {
			return fmt.Errorf("patch_deployment requires Params[\"deploy\"]")
		}
		slog.Info("patching deployment", "namespace", namespace, "deploy", deployName)
		_, err := client.PatchDeployment(ctx, namespace, deployName, []byte(patch))
		return err

	case ActionManualIntervention:
		// This is a manual action - just log it and return success
		slog.Info("manual intervention required", "action", rem.Description, "target", rem.Target)
		fmt.Printf("Manual intervention required: %s\n", rem.Description)
		return nil

	case ActionActionProfile:
		// This is a manual action - just log it and return success
		slog.Info("application profiling recommended", "target", rem.Target)
		fmt.Printf("Application profiling recommended for: %s\n", rem.Target)
		return nil

	default:
		return fmt.Errorf("unknown action %q", rem.Action)
	}
}

// checkRetryLimit returns an error if the target has exceeded MaxRetries in the
// current hour window, or if a cooldown period is still active since the last apply.
func (r *Remediator) checkRetryLimit(target string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	rec, ok := r.retries[target]
	if !ok || time.Now().After(rec.windowEnd) {
		// New or expired window — reset.
		r.retries[target] = &retryRecord{count: 0, windowEnd: time.Now().Add(time.Hour)}
		rec = r.retries[target]
	}

	if rec.count >= r.config.MaxRetries {
		return fmt.Errorf(
			"retry limit %d reached for %s (resets at %s)",
			r.config.MaxRetries, target, rec.windowEnd.Format(time.RFC3339),
		)
	}

	// Enforce minimum interval between consecutive applies.
	if r.config.CooldownSecs > 0 && !rec.lastApplied.IsZero() {
		cooldown := time.Duration(r.config.CooldownSecs) * time.Second
		if elapsed := time.Since(rec.lastApplied); elapsed < cooldown {
			return fmt.Errorf(
				"cooldown active for %s: %s remaining",
				target, (cooldown - elapsed).Round(time.Second),
			)
		}
	}

	return nil
}

// recordAttempt increments the retry counter and stamps the last apply time.
func (r *Remediator) recordAttempt(target string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if rec, ok := r.retries[target]; ok {
		rec.count++
		rec.lastApplied = time.Now()
	}
}

// splitTarget parses "namespace/name" into its components.
func splitTarget(target string) (namespace, name string, err error) {
	parts := strings.SplitN(target, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid target %q: expected namespace/name", target)
	}
	return parts[0], parts[1], nil
}
