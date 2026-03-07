package clustercontext

// ClusterCheck is the result of a single cluster validation check.
type ClusterCheck struct {
	Name    string
	Status  string // "pass", "fail", "warn"
	Message string
	Details map[string]string
}

// ClusterAnalysis aggregates all checks performed against a live cluster.
type ClusterAnalysis struct {
	Checks []ClusterCheck
}
