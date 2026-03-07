package rules

import (
	"fmt"

	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

type MissingLivenessProbe struct{}

func (r *MissingLivenessProbe) Name() string        { return "missing-liveness-probe" }
func (r *MissingLivenessProbe) Description() string { return "Container missing livenessProbe" }
func (r *MissingLivenessProbe) Severity() rules.Severity { return rules.SeverityMedium }

func (r *MissingLivenessProbe) Check(m *manifest.ParsedManifest) []rules.Issue {
	containers := getContainers(m)
	var issues []rules.Issue
	for i, c := range containers {
		if _, ok := c["livenessProbe"]; !ok {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      fmt.Sprintf("spec.containers[%d].livenessProbe", i),
				Message:    "container does not define a livenessProbe",
				Suggestion: "Add a livenessProbe so Kubernetes can restart stuck containers automatically",
			})
		}
	}
	return issues
}
