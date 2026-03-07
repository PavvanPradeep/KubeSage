package rules

import (
	"fmt"

	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

// BrokenIngress detects Ingress resources that target a Service not present in the manifest set.
type BrokenIngress struct {
	Graph *dependencygraph.Graph
}

func (r *BrokenIngress) Name() string        { return "broken-ingress" }
func (r *BrokenIngress) Description() string { return "Ingress targets a Service not in the manifest set" }
func (r *BrokenIngress) Severity() rules.Severity { return rules.SeverityHigh }

func (r *BrokenIngress) Check(m *manifest.ParsedManifest) []rules.Issue {
	if m.Kind != "Ingress" || r.Graph == nil {
		return nil
	}
	node := dependencygraph.Node{Kind: "Ingress", Name: m.Name, Namespace: m.Namespace}
	var issues []rules.Issue
	for _, e := range r.Graph.GetDependencies(node) {
		if e.To.Kind != "Service" {
			continue
		}
		if _, exists := r.Graph.NodeExists(e.To); !exists {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("Ingress/%s", m.Name),
				Field:      "spec.rules",
				Message:    fmt.Sprintf("Ingress backend references Service %q which is not in the manifest set", e.To.Name),
				Suggestion: fmt.Sprintf("Add Service %q to the manifest or verify the service name is correct", e.To.Name),
			})
		}
	}
	return issues
}
