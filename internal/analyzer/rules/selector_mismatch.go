package rules

import (
	"fmt"

	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

// SelectorMismatch detects Services whose selector matches no Deployment/Pod in the manifest set.
type SelectorMismatch struct {
	Graph *dependencygraph.Graph
}

func (r *SelectorMismatch) Name() string        { return "selector-mismatch" }
func (r *SelectorMismatch) Description() string { return "Service selector matches no pods or deployments" }
func (r *SelectorMismatch) Severity() rules.Severity { return rules.SeverityHigh }

func (r *SelectorMismatch) Check(m *manifest.ParsedManifest) []rules.Issue {
	if m.Kind != "Service" || r.Graph == nil {
		return nil
	}
	selector := nestedStringMap(m.Raw, "spec", "selector")
	if len(selector) == 0 {
		return nil
	}
	node := dependencygraph.Node{Kind: "Service", Name: m.Name, Namespace: m.Namespace}
	deps := r.Graph.GetDependencies(node)
	for _, e := range deps {
		if e.Type == dependencygraph.EdgeSelects {
			return nil 
		}
	}
	return []rules.Issue{{
		Rule:       r.Name(),
		Severity:   r.Severity(),
		Resource:   fmt.Sprintf("Service/%s", m.Name),
		Field:      "spec.selector",
		Message:    fmt.Sprintf("Service selector %v matches no Deployment or Pod in the manifest set", selector),
		Suggestion: "Ensure a Deployment or Pod with matching labels exists in the same namespace",
	}}
}


