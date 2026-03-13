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
		return []Remediation{
			{
				Action:      ActionRestartPod,
				Target:      target,
				Description: "Delete the pod so Kubernetes recreates it",
				Safe:        true,
			},
		}

	case "OOMKilled":
		return []Remediation{
			{
				Action:      ActionRestartPod,
				Target:      target,
				Description: "Restart the pod to recover service",
				Safe:        true,
			},
			// ActionPatchDeploy requires Params["deploy"] and Params["patch"] which are
			// not available without deployment context; apply manually via `kubectl patch`.
		}

	case "ImagePullBackOff":
		return []Remediation{
			{
				Action:      ActionRecreatePod,
				Target:      target,
				Description: "Recreate pod after fixing the image reference or credentials",
				Safe:        false,
			},
		}

	case "FailedScheduling":
		return []Remediation{
			{
				Action:      ActionScaleUp,
				Target:      target,
				Description: "Scale up the deployment replica count to trigger rescheduling",
				Safe:        false,
			},
		}

	case "CreateContainerError":
		return []Remediation{
			{
				Action:      ActionRecreatePod,
				Target:      target,
				Description: "Recreate pod after ensuring all referenced Secrets/ConfigMaps exist",
				Safe:        false,
			},
		}
	}

	return nil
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
