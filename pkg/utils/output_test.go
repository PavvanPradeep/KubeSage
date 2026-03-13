package utils

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"KubeSage/pkg/rules"
)

func TestFormatTable_NoIssues(t *testing.T) {
	// Verify empty slice does not panic.
	FormatTable(nil)
}

func TestPrintJSON(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]interface{}{"key": "value", "count": 3}

	if err := PrintJSON(&buf, data); err != nil {
		t.Fatalf("PrintJSON error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("PrintJSON produced invalid JSON: %v", err)
	}
	if parsed["key"] != "value" {
		t.Errorf("unexpected value in JSON output: %v", parsed)
	}
}

func TestPrintYAML(t *testing.T) {
	var buf bytes.Buffer
	data := map[string]string{"key": "value"}

	if err := PrintYAML(&buf, data); err != nil {
		t.Fatalf("PrintYAML error: %v", err)
	}
	if !strings.Contains(buf.String(), "key: value") {
		t.Errorf("expected 'key: value' in YAML output, got: %s", buf.String())
	}
}

func TestWriteOutput_JSON(t *testing.T) {
	issues := []rules.Issue{
		{Rule: "no-latest-tag", Severity: rules.SeverityHigh, Resource: "Deployment/app"},
	}
	output := AnalysisOutput{Issues: issues, Total: len(issues)}

	// WriteOutput writes to os.Stdout; we verify no error is returned.
	called := false
	err := WriteOutput("json", output, func() { called = true })
	if err != nil {
		t.Fatalf("WriteOutput JSON error: %v", err)
	}
	if called {
		t.Error("textFn should not be called for json format")
	}
}

func TestWriteOutput_Text(t *testing.T) {
	called := false
	err := WriteOutput("text", nil, func() { called = true })
	if err != nil {
		t.Fatalf("WriteOutput text error: %v", err)
	}
	if !called {
		t.Error("textFn should be called for text format")
	}
}
