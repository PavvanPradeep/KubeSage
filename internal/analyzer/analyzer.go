package analyzer

import (
	analyzerrules "KubeSage/internal/analyzer/rules"
	"KubeSage/internal/dependencygraph"
	"KubeSage/pkg/rules"
)

// NewDefaultAnalyzer returns a rules.Engine pre-loaded with all built-in analysis rules.
// If graph is non-nil, dependency-aware rules are also registered.
func NewDefaultAnalyzer(graph *dependencygraph.Graph) *rules.Engine {
	e := rules.NewEngine()
	e.Register(&analyzerrules.NoLatestTag{})
	e.Register(&analyzerrules.MissingResourceLimits{})
	e.Register(&analyzerrules.MissingReadinessProbe{})
	e.Register(&analyzerrules.MissingLivenessProbe{})
	e.Register(&analyzerrules.PrivilegedContainer{})
	e.Register(&analyzerrules.RunAsRoot{})
	e.Register(&analyzerrules.DeprecatedAPI{})
	if graph != nil {
		e.Register(&analyzerrules.SelectorMismatch{Graph: graph})
		e.Register(&analyzerrules.MissingConfigMap{Graph: graph})
		e.Register(&analyzerrules.MissingSecret{Graph: graph})
		e.Register(&analyzerrules.BrokenIngress{Graph: graph})
	}
	return e
}
