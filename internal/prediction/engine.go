package prediction

import (
	"KubeSage/internal/clustercontext"
	"KubeSage/internal/dependencygraph"
	"KubeSage/pkg/rules"
)

// Predict aggregates issues, broken graph edges, and cluster checks into a risk prediction.
func Predict(
	issues []rules.Issue,
	brokenEdges []dependencygraph.Edge,
	clusterChecks []clustercontext.ClusterCheck,
) *PredictionResult {
	var factors []RiskFactor

	// Convert manifest analysis issues to risk factors.
	for _, issue := range issues {
		factors = append(factors, RiskFactor{
			Category:    "Configuration",
			Description: issue.Message,
			Risk:        issueRisk(issue.Severity),
		})
	}

	// Convert broken dependency edges to risk factors.
	for _, edge := range brokenEdges {
		factors = append(factors, RiskFactor{
			Category:    "Dependencies",
			Description: edge.Reason,
			Risk:        RiskHigh,
		})
	}

	// Convert cluster context checks to risk factors.
	for _, check := range clusterChecks {
		if check.Status == "fail" {
			factors = append(factors, RiskFactor{
				Category:    "Cluster",
				Description: check.Message,
				Risk:        riskFromCheckStatus(check),
			})
		} else if check.Status == "warn" {
			factors = append(factors, RiskFactor{
				Category:    "Cluster",
				Description: check.Message,
				Risk:        RiskMedium,
			})
		}
	}

	overall := calculateOverall(factors)
	return &PredictionResult{
		OverallRisk: overall,
		Factors:     factors,
	}
}

func issueRisk(s rules.Severity) RiskLevel {
	switch s {
	case rules.SeverityCritical:
		return RiskCritical
	case rules.SeverityHigh:
		return RiskHigh
	case rules.SeverityMedium:
		return RiskMedium
	default:
		return RiskLow
	}
}

func riskFromCheckStatus(check clustercontext.ClusterCheck) RiskLevel {
	// namespace-exists and node-capacity failures are critical; quota and secrets are high.
	switch check.Name {
	case "namespace-exists", "node-capacity":
		return RiskCritical
	default:
		return RiskHigh
	}
}

// calculateOverall applies the risk escalation rules from the spec.
func calculateOverall(factors []RiskFactor) RiskLevel {
	if len(factors) == 0 {
		return RiskLow
	}

	var mediumCount int
	highest := RiskLow

	for _, f := range factors {
		switch f.Risk {
		case RiskCritical:
			return RiskCritical
		case RiskHigh:
			highest = RiskHigh
		case RiskMedium:
			mediumCount++
		}
	}

	if highest == RiskHigh {
		return RiskHigh
	}
	if mediumCount > 1 {
		return RiskHigh
	}
	if mediumCount == 1 {
		return RiskMedium
	}
	return RiskLow
}
