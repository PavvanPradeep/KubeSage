package rules

import (
	"fmt"

	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

type RunAsRoot struct{}

func (r *RunAsRoot) Name() string        { return "run-as-root" }
func (r *RunAsRoot) Description() string { return "Container may run as root user" }
func (r *RunAsRoot) Severity() rules.Severity { return rules.SeverityHigh }

func (r *RunAsRoot) Check(m *manifest.ParsedManifest) []rules.Issue {
	containers := getContainers(m)
	var issues []rules.Issue
	for i, c := range containers {
		sc, _ := c["securityContext"].(map[string]interface{})

		// Check runAsUser: 0
		if uid, ok := nestedInt64(c, "securityContext", "runAsUser"); ok && uid == 0 {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      fmt.Sprintf("spec.containers[%d].securityContext.runAsUser", i),
				Message:    "container explicitly runs as root (runAsUser: 0)",
				Suggestion: "Set runAsUser to a non-zero UID and set runAsNonRoot: true",
			})
			continue
		}

		// Check runAsNonRoot not set (or explicitly false) when no explicit non-zero UID
		if sc != nil {
			nonRoot, nonRootSet := sc["runAsNonRoot"]
			if nonRootSet {
				if b, ok := nonRoot.(bool); ok && !b {
					issues = append(issues, rules.Issue{
						Rule:       r.Name(),
						Severity:   r.Severity(),
						Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
						Field:      fmt.Sprintf("spec.containers[%d].securityContext.runAsNonRoot", i),
						Message:    "container has runAsNonRoot set to false",
						Suggestion: "Set runAsNonRoot: true and specify a non-zero runAsUser",
					})
				}
				continue
			}
		}

		// No securityContext or runAsNonRoot not set at all
		if sc == nil || func() bool { _, ok := sc["runAsUser"]; return !ok }() {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      fmt.Sprintf("spec.containers[%d].securityContext", i),
				Message:    "container does not set runAsNonRoot, may run as root",
				Suggestion: "Set securityContext.runAsNonRoot: true and specify a non-zero runAsUser",
			})
		}
	}
	return issues
}
