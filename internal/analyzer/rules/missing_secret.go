package rules

import (
	"fmt"

	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

// MissingSecret detects Deployments that reference a Secret not present in the manifest set.
type MissingSecret struct {
	Graph *dependencygraph.Graph
}

func (r *MissingSecret) Name() string        { return "missing-secret" }
func (r *MissingSecret) Description() string { return "Deployment references a Secret not in the manifest set" }
func (r *MissingSecret) Severity() rules.Severity { return rules.SeverityHigh }

func (r *MissingSecret) Check(m *manifest.ParsedManifest) []rules.Issue {
	if r.Graph == nil {
		return nil
	}
	switch m.Kind {
	case "Deployment", "StatefulSet", "DaemonSet", "ReplicaSet", "Job":
	default:
		return nil
	}
	node := dependencygraph.Node{Kind: m.Kind, Name: m.Name, Namespace: m.Namespace}
	var issues []rules.Issue
	for _, e := range r.Graph.GetDependencies(node) {
		if e.To.Kind != "Secret" {
			continue
		}
		if _, exists := r.Graph.NodeExists(e.To); !exists {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      "spec",
				Message:    fmt.Sprintf("references Secret %q which is not in the manifest set", e.To.Name),
				Suggestion: fmt.Sprintf("Add Secret %q to the manifest or ensure it exists in the cluster", e.To.Name),
			})
		}
	}
	return issues
}
