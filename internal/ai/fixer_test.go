package ai

import (
	"context"
	"strings"
	"testing"

	"KubeSage/pkg/rules"
)

// mockClient is a test double that returns a predetermined response.
type mockClient struct {
	response string
	err      error
}

func (m *mockClient) Complete(_ context.Context, _ AIRequest) (*AIResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &AIResponse{Content: m.response, Model: "mock"}, nil
}

const goodResponse = `
` + "```yaml" + `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx
spec:
  template:
    spec:
      containers:
      - name: nginx
        image: nginx:1.25.3
        resources:
          requests:
            cpu: "100m"
            memory: "128Mi"
          limits:
            cpu: "500m"
            memory: "256Mi"
` + "```" + `

Changes made:
1. Replaced ` + "`" + `nginx:latest` + "`" + ` with ` + "`" + `nginx:1.25.3` + "`" + ` to pin the image version.
2. Added resource requests and limits as required by cluster policy.
`

func TestFixManifest_Success(t *testing.T) {
	client := &mockClient{response: goodResponse}

	req := FixRequest{
		OriginalYAML: "apiVersion: apps/v1\nkind: Deployment\n",
		Issues: []rules.Issue{
			{
				Rule:       "no-latest-tag",
				Severity:   rules.SeverityHigh,
				Field:      "spec.containers[0].image",
				Message:    "image uses :latest tag",
				Suggestion: "pin to a specific version",
			},
			{
				Rule:     "missing-resource-limits",
				Severity: rules.SeverityMedium,
				Message:  "no resource limits set",
			},
		},
	}

	result, err := FixManifest(context.Background(), client, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(result.FixedYAML, "nginx:1.25.3") {
		t.Errorf("expected fixed YAML to contain pinned image, got:\n%s", result.FixedYAML)
	}
	if !strings.Contains(result.Explanation, "Changes made") {
		t.Errorf("expected explanation to be populated, got:\n%s", result.Explanation)
	}
}

func TestFixManifest_AIError(t *testing.T) {
	client := &mockClient{err: errTest("simulated AI failure")}
	_, err := FixManifest(context.Background(), client, FixRequest{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

type errTest string

func (e errTest) Error() string { return string(e) }

var _ error = errTest("")

func TestParseFixResponse_MissingFence(t *testing.T) {
	_, _, err := parseFixResponse("no yaml block here")
	if err == nil {
		t.Fatal("expected error for missing fence")
	}
}

func TestParseFixResponse_UnclosedFence(t *testing.T) {
	_, _, err := parseFixResponse("```yaml\nsome: yaml\n")
	if err == nil {
		t.Fatal("expected error for unclosed fence")
	}
}

func TestParseFixResponse_EmptyYAML(t *testing.T) {
	_, _, err := parseFixResponse("```yaml\n```\nexplanation here")
	if err == nil {
		t.Fatal("expected error for empty yaml block")
	}
}

func TestParseFixResponse_ExplanationExtracted(t *testing.T) {
	input := "```yaml\nfoo: bar\n```\nThis is the explanation."
	yaml, explanation, err := parseFixResponse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if yaml != "foo: bar" {
		t.Errorf("unexpected yaml: %q", yaml)
	}
	if explanation != "This is the explanation." {
		t.Errorf("unexpected explanation: %q", explanation)
	}
}

func TestBuildFixPrompt_ContainsIssues(t *testing.T) {
	req := FixRequest{
		OriginalYAML: "kind: Deployment",
		Issues: []rules.Issue{
			{Rule: "no-latest-tag", Severity: rules.SeverityHigh, Message: "uses latest"},
		},
	}
	prompt := buildFixPrompt(req)
	if !strings.Contains(prompt, "no-latest-tag") {
		t.Error("prompt missing rule name")
	}
	if !strings.Contains(prompt, "uses latest") {
		t.Error("prompt missing issue message")
	}
	if !strings.Contains(prompt, "kind: Deployment") {
		t.Error("prompt missing original yaml")
	}
}
