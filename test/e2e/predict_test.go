package e2e

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestPredict_BadManifest(t *testing.T) {
	path := filepath.Join(testdataDir, "bad-deployment.yaml")
	stdout, _, code := runCmd(t, "predict", path)

	// Bad manifest → HIGH risk → exit 1.
	if code != 1 {
		t.Errorf("expected exit code 1 for bad manifest, got %d\nstdout: %s", code, stdout)
	}
	if !strings.Contains(stdout, "Deployment Risk:") {
		t.Errorf("expected risk header in output\nstdout: %s", stdout)
	}
	if !strings.Contains(stdout, "HIGH") && !strings.Contains(stdout, "CRITICAL") {
		t.Errorf("expected HIGH or CRITICAL risk for bad manifest\nstdout: %s", stdout)
	}
}

func TestPredict_CleanManifest(t *testing.T) {
	path := filepath.Join(testdataDir, "clean-deployment.yaml")
	stdout, _, code := runCmd(t, "predict", path)

	// Clean manifest → LOW or MEDIUM risk → exit 0.
	if code != 0 {
		t.Errorf("expected exit code 0 for clean manifest, got %d\nstdout: %s", code, stdout)
	}
	if strings.Contains(stdout, "HIGH") || strings.Contains(stdout, "CRITICAL") {
		t.Errorf("did not expect HIGH/CRITICAL risk for clean manifest\nstdout: %s", stdout)
	}
}

func TestPredict_JSONOutput(t *testing.T) {
	path := filepath.Join(testdataDir, "bad-deployment.yaml")
	stdout, _, _ := runCmd(t, "predict", "--output-format", "json", path)

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("invalid JSON output: %v\nraw: %s", err, stdout)
	}

	if _, ok := result["overall_risk"]; !ok {
		t.Errorf("expected 'overall_risk' field in JSON output\nstdout: %s", stdout)
	}
	if _, ok := result["factors"]; !ok {
		t.Errorf("expected 'factors' field in JSON output\nstdout: %s", stdout)
	}
}

func TestPredict_YAMLOutput(t *testing.T) {
	path := filepath.Join(testdataDir, "bad-deployment.yaml")
	stdout, _, _ := runCmd(t, "predict", "--output-format", "yaml", path)

	if !strings.Contains(stdout, "overall_risk:") {
		t.Errorf("expected 'overall_risk:' key in YAML output\nstdout: %s", stdout)
	}
}
