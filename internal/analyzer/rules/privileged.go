package rules

import (
	"fmt"

	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

type PrivilegedContainer struct{}

func (r *PrivilegedContainer) Name() string        { return "privileged-container" }
func (r *PrivilegedContainer) Description() string { return "Container runs with securityContext.privileged: true" }
func (r *PrivilegedContainer) Severity() rules.Severity { return rules.SeverityCritical }

func (r *PrivilegedContainer) Check(m *manifest.ParsedManifest) []rules.Issue {
	containers := getContainers(m)
	var issues []rules.Issue
	for i, c := range containers {
		privileged, ok := nestedBool(c, "securityContext", "privileged")
		if ok && privileged {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      fmt.Sprintf("spec.containers[%d].securityContext.privileged", i),
				Message:    "container runs in privileged mode, giving it full host access",
				Suggestion: "Remove securityContext.privileged or set it to false",
			})
		}
	}
	return issues
}
