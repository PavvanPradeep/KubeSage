package ai

import (
	"context"
	"fmt"
	"strings"

	"KubeSage/pkg/rules"
)

const fixerSystemPrompt = `You are an expert Kubernetes platform engineer.
Your job is to fix Kubernetes manifest YAML files based on a list of detected issues.

Rules:
- Return the complete corrected YAML, wrapped in a code block: ` + "```yaml" + ` ... ` + "```" + `
- After the code block, write a short explanation of every change made.
- Do not add any text before the YAML code block.
- Preserve all fields that are not related to the reported issues.
- Only return valid Kubernetes YAML.`

// FixRequest carries the input needed to fix a manifest.
type FixRequest struct {
	OriginalYAML string
	Issues       []rules.Issue
}

// FixResult contains the AI-generated corrected YAML and its explanation.
type FixResult struct {
	FixedYAML   string
	Explanation string
}

// FixManifest sends the manifest and its issues to the AI client and returns
// the corrected YAML along with a human-readable explanation.
func FixManifest(ctx context.Context, client Client, req FixRequest) (*FixResult, error) {
	userPrompt := buildFixPrompt(req)

	aiResp, err := client.Complete(ctx, AIRequest{
		SystemPrompt: fixerSystemPrompt,
		UserPrompt:   userPrompt,
	})
	if err != nil {
		return nil, fmt.Errorf("ai completion: %w", err)
	}

	fixedYAML, explanation, err := parseFixResponse(aiResp.Content)
	if err != nil {
		return nil, fmt.Errorf("parse ai response: %w", err)
	}

	return &FixResult{
		FixedYAML:   fixedYAML,
		Explanation: explanation,
	}, nil
}

// buildFixPrompt constructs the user-facing prompt from the request.
func buildFixPrompt(req FixRequest) string {
	var sb strings.Builder

	sb.WriteString("Fix the following Kubernetes manifest.\n\n")
	sb.WriteString("## Detected Issues\n\n")

	for i, issue := range req.Issues {
		sb.WriteString(fmt.Sprintf("%d. [%s] %s", i+1, issue.Severity, issue.Rule))
		if issue.Field != "" {
			sb.WriteString(fmt.Sprintf(" (field: %s)", issue.Field))
		}
		if issue.Message != "" {
			sb.WriteString(fmt.Sprintf(": %s", issue.Message))
		}
		if issue.Suggestion != "" {
			sb.WriteString(fmt.Sprintf(" — Suggestion: %s", issue.Suggestion))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n## Original YAML\n\n```yaml\n")
	sb.WriteString(req.OriginalYAML)
	sb.WriteString("\n```\n")

	return sb.String()
}

// parseFixResponse extracts the YAML block and the explanation from the AI response.
// Expected format:
//
//	```yaml
//	<fixed yaml>
//	```
//	<explanation text>
func parseFixResponse(content string) (fixedYAML string, explanation string, err error) {
	const openFence = "```yaml"
	const closeFence = "```"

	start := strings.Index(content, openFence)
	if start == -1 {
		return "", "", fmt.Errorf("response does not contain a ```yaml code block")
	}

	afterOpen := start + len(openFence)
	// Skip the newline immediately after the opening fence.
	if afterOpen < len(content) && content[afterOpen] == '\n' {
		afterOpen++
	}

	closeSearch := content[afterOpen:]
	closeIdx := strings.Index(closeSearch, closeFence)
	if closeIdx == -1 {
		return "", "", fmt.Errorf("response yaml code block is not closed")
	}

	fixedYAML = strings.TrimSpace(closeSearch[:closeIdx])
	if fixedYAML == "" {
		return "", "", fmt.Errorf("ai returned an empty YAML block")
	}

	afterClose := afterOpen + closeIdx + len(closeFence)
	explanation = strings.TrimSpace(content[afterClose:])

	return fixedYAML, explanation, nil
}
