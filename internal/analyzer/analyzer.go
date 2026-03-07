package analyzer

import (
	analyzerrules "KubeSage/internal/analyzer/rules"
	"KubeSage/pkg/rules"
)

// NewDefaultAnalyzer returns a rules.Engine pre-loaded with all built-in analysis rules.
func NewDefaultAnalyzer() *rules.Engine {
	e := rules.NewEngine()
	e.Register(&analyzerrules.NoLatestTag{})
	e.Register(&analyzerrules.MissingResourceLimits{})
	e.Register(&analyzerrules.MissingReadinessProbe{})
	e.Register(&analyzerrules.MissingLivenessProbe{})
	e.Register(&analyzerrules.PrivilegedContainer{})
	e.Register(&analyzerrules.RunAsRoot{})
	e.Register(&analyzerrules.DeprecatedAPI{})
	return e
}
