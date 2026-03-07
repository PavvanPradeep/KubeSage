package rules

import "KubeSage/internal/manifest"

// Engine runs a set of registered rules against a collection of manifests.
type Engine struct {
	rules []Rule
}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) Register(r Rule) {
	e.rules = append(e.rules, r)
}

// Analyze runs all registered rules against every manifest and returns all issues found.
func (e *Engine) Analyze(manifests []manifest.ParsedManifest) []Issue {
	var issues []Issue
	for i := range manifests {
		for _, r := range e.rules {
			issues = append(issues, r.Check(&manifests[i])...)
		}
	}
	return issues
}
