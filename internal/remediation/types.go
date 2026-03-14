package remediation

import "time"

// DebugReport is the result of diagnosing a failing pod.
type DebugReport struct {
	PodName     string   `json:"pod_name"`
	Namespace   string   `json:"namespace"`
	RootCause   string   `json:"root_cause"`
	Evidence    []string `json:"evidence"`
	Suggestions []string `json:"suggestions"`
}

// RemediationAction is a specific corrective action.
type RemediationAction string

const (
	ActionRestartPod         RemediationAction = "restart_pod"
	ActionScaleUp            RemediationAction = "scale_up"
	ActionPatchDeploy        RemediationAction = "patch_deployment"
	ActionRecreatePod        RemediationAction = "recreate_pod"
	ActionManualIntervention RemediationAction = "manual_intervention"
	ActionActionProfile      RemediationAction = "profile_app"
)

// Remediation is a single suggested or applicable fix.
type Remediation struct {
	Action      RemediationAction
	Target      string            // "namespace/name"
	Description string
	Safe        bool              // true means auto-apply is permitted
	Params      map[string]string // action-specific data (e.g. "patch", "replicas")
}

// RemediationConfig controls retry and approval behaviour.
type RemediationConfig struct {
	MaxRetries   int
	CooldownSecs int
	AutoApprove  bool // if false, only suggest; never apply
}

// retryRecord tracks attempts within a rolling hour window and the last apply time
// for cooldown enforcement.
type retryRecord struct {
	count       int
	windowEnd   time.Time
	lastApplied time.Time
}
