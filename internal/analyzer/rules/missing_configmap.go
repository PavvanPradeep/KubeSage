package rules

import (
	"fmt"

	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

// MissingConfigMap detects Deployments that reference a ConfigMap not present in the manifest set.
type MissingConfigMap struct {
	Graph *dependencygraph.Graph
}

func (r *MissingConfigMap) Name() string        { return "missing-configmap" }
func (r *MissingConfigMap) Description() string { return "Deployment references a ConfigMap not in the manifest set" }
func (r *MissingConfigMap) Severity() rules.Severity { return rules.SeverityHigh }

func (r *MissingConfigMap) Check(m *manifest.ParsedManifest) []rules.Issue {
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
		if e.To.Kind != "ConfigMap" {
			continue
		}
		if _, exists := r.Graph.NodeExists(e.To); !exists {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      "spec",
				Message:    fmt.Sprintf("references ConfigMap %q which is not in the manifest set", e.To.Name),
				Suggestion: fmt.Sprintf("Add ConfigMap %q to the manifest or ensure it exists in the cluster", e.To.Name),
			})
		}
	}
	return issues
}
