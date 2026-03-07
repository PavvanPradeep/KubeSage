package rules

import (
	"fmt"

	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

type MissingReadinessProbe struct{}

func (r *MissingReadinessProbe) Name() string        { return "missing-readiness-probe" }
func (r *MissingReadinessProbe) Description() string { return "Container missing readinessProbe" }
func (r *MissingReadinessProbe) Severity() rules.Severity { return rules.SeverityMedium }

func (r *MissingReadinessProbe) Check(m *manifest.ParsedManifest) []rules.Issue {
	containers := getContainers(m)
	var issues []rules.Issue
	for i, c := range containers {
		if _, ok := c["readinessProbe"]; !ok {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      fmt.Sprintf("spec.containers[%d].readinessProbe", i),
				Message:    "container does not define a readinessProbe",
				Suggestion: "Add a readinessProbe so traffic is not routed to containers that are not ready",
			})
		}
	}
	return issues
}
