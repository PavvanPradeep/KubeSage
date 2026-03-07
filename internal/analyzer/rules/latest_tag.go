package rules

import (
	"fmt"
	"strings"

	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

type NoLatestTag struct{}

func (r *NoLatestTag) Name() string        { return "no-latest-tag" }
func (r *NoLatestTag) Description() string { return "Container image uses ':latest' tag or has no tag" }
func (r *NoLatestTag) Severity() rules.Severity { return rules.SeverityHigh }

func (r *NoLatestTag) Check(m *manifest.ParsedManifest) []rules.Issue {
	containers := getContainers(m)
	var issues []rules.Issue
	for i, c := range containers {
		image, _ := c["image"].(string)
		if image == "" {
			continue
		}
		if strings.HasSuffix(image, ":latest") || !strings.Contains(image, ":") {
			issues = append(issues, rules.Issue{
				Rule:       r.Name(),
				Severity:   r.Severity(),
				Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
				Field:      fmt.Sprintf("spec.containers[%d].image", i),
				Message:    fmt.Sprintf("image %q uses ':latest' tag or has no tag", image),
				Suggestion: "Pin the image to a specific version (e.g., nginx:1.25.3)",
			})
		}
	}
	return issues
}
