package rules

import (
	"fmt"

	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

type MissingResourceLimits struct{}

func (r *MissingResourceLimits) Name() string        { return "missing-resource-limits" }
func (r *MissingResourceLimits) Description() string { return "Container missing resources.limits or resources.requests" }
func (r *MissingResourceLimits) Severity() rules.Severity { return rules.SeverityHigh }

func (r *MissingResourceLimits) Check(m *manifest.ParsedManifest) []rules.Issue {
	containers := getContainers(m)
	var issues []rules.Issue
	for i, c := range containers {
		res, _ := c["resources"].(map[string]interface{})
		if res == nil {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      fmt.Sprintf("spec.containers[%d].resources", i),
				Message:    "container has no resource requests or limits defined",
				Suggestion: "Set resources.requests and resources.limits to prevent resource starvation",
			})
			continue
		}
		if _, hasLimits := res["limits"]; !hasLimits {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      fmt.Sprintf("spec.containers[%d].resources.limits", i),
				Message:    "container has no resource limits defined",
				Suggestion: "Set resources.limits to prevent unbounded resource usage",
			})
		}
		if _, hasRequests := res["requests"]; !hasRequests {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      fmt.Sprintf("spec.containers[%d].resources.requests", i),
				Message:    "container has no resource requests defined",
				Suggestion: "Set resources.requests to allow the scheduler to place pods correctly",
			})
		}
	}
	return issues
}
