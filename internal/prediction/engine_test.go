package prediction_test

import (
	"testing"

	"KubeSage/internal/clustercontext"
	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/prediction"
	"KubeSage/pkg/rules"
)

func TestPredict_NoInputs(t *testing.T) {
	result := prediction.Predict(nil, nil, nil)
	if result.OverallRisk != prediction.RiskLow {
		t.Errorf("expected LOW with no inputs, got %s", result.OverallRisk)
	}
}

func TestPredict_CriticalIssue(t *testing.T) {
	issues := []rules.Issue{
		{Rule: "privileged-container", Severity: rules.SeverityCritical, Message: "container is privileged"},
	}
	result := prediction.Predict(issues, nil, nil)
	if result.OverallRisk != prediction.RiskCritical {
		t.Errorf("expected CRITICAL, got %s", result.OverallRisk)
	}
}

func TestPredict_HighIssue(t *testing.T) {
	issues := []rules.Issue{
		{Rule: "no-latest-tag", Severity: rules.SeverityHigh, Message: "latest tag"},
	}
	result := prediction.Predict(issues, nil, nil)
	if result.OverallRisk != prediction.RiskHigh {
		t.Errorf("expected HIGH, got %s", result.OverallRisk)
	}
}

func TestPredict_MultipleMediumEscalates(t *testing.T) {
	issues := []rules.Issue{
		{Rule: "missing-readiness-probe", Severity: rules.SeverityMedium, Message: "no probe"},
		{Rule: "missing-liveness-probe", Severity: rules.SeverityMedium, Message: "no probe"},
	}
	result := prediction.Predict(issues, nil, nil)
	if result.OverallRisk != prediction.RiskHigh {
		t.Errorf("expected HIGH for multiple MEDIUM issues, got %s", result.OverallRisk)
	}
}

func TestPredict_SingleMedium(t *testing.T) {
	issues := []rules.Issue{
		{Rule: "missing-readiness-probe", Severity: rules.SeverityMedium, Message: "no probe"},
	}
	result := prediction.Predict(issues, nil, nil)
	if result.OverallRisk != prediction.RiskMedium {
		t.Errorf("expected MEDIUM, got %s", result.OverallRisk)
	}
}

func TestPredict_BrokenEdgeIsHigh(t *testing.T) {
	edges := []dependencygraph.Edge{
		{
			From:   dependencygraph.Node{Kind: "Service", Name: "svc"},
			To:     dependencygraph.Node{Kind: "Deployment", Name: "missing"},
			Type:   dependencygraph.EdgeSelects,
			Reason: "Service selector matches no pods",
		},
	}
	result := prediction.Predict(nil, edges, nil)
	if result.OverallRisk != prediction.RiskHigh {
		t.Errorf("expected HIGH for broken edge, got %s", result.OverallRisk)
	}
}

func TestPredict_FailedClusterCheckCritical(t *testing.T) {
	checks := []clustercontext.ClusterCheck{
		{Name: "node-capacity", Status: "fail", Message: "memory exceeds node capacity"},
	}
	result := prediction.Predict(nil, nil, checks)
	if result.OverallRisk != prediction.RiskCritical {
		t.Errorf("expected CRITICAL for failed node-capacity, got %s", result.OverallRisk)
	}
}

func TestPredict_FailedNamespaceCheckCritical(t *testing.T) {
	checks := []clustercontext.ClusterCheck{
		{Name: "namespace-exists", Status: "fail", Message: "namespace not found"},
	}
	result := prediction.Predict(nil, nil, checks)
	if result.OverallRisk != prediction.RiskCritical {
		t.Errorf("expected CRITICAL for failed namespace check, got %s", result.OverallRisk)
	}
}

func TestPredict_WarnedClusterCheckIsMedium(t *testing.T) {
	checks := []clustercontext.ClusterCheck{
		{Name: "resource-quota", Status: "warn", Message: "could not fetch quota"},
	}
	result := prediction.Predict(nil, nil, checks)
	if result.OverallRisk != prediction.RiskMedium {
		t.Errorf("expected MEDIUM for warned check, got %s", result.OverallRisk)
	}
}

func TestPredict_FactorsPopulated(t *testing.T) {
	issues := []rules.Issue{
		{Rule: "no-latest-tag", Severity: rules.SeverityHigh, Message: "latest tag"},
	}
	result := prediction.Predict(issues, nil, nil)
	if len(result.Factors) != 1 {
		t.Errorf("expected 1 factor, got %d", len(result.Factors))
	}
}
