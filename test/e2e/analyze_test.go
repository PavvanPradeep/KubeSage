package e2e

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var (
	binaryPath  string
	testdataDir string
	moduleRoot  string
)

// TestMain builds the kubesage binary once before running all e2e tests.
func TestMain(m *testing.M) {
	_, testFile, _, _ := runtime.Caller(0)
	dir := filepath.Dir(testFile)
	testdataDir = filepath.Join(dir, "testdata")
	moduleRoot = filepath.Join(dir, "..", "..")

	bin := filepath.Join(os.TempDir(), "kubesage-e2e")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	binaryPath = bin

	buildCmd := exec.Command("go", "build", "-o", binaryPath, "./cmd/cli")
	buildCmd.Dir = moduleRoot
	buildCmd.Stdout = os.Stderr
	buildCmd.Stderr = os.Stderr
	if err := buildCmd.Run(); err != nil {
		panic("failed to build kubesage: " + err.Error())
	}

	code := m.Run()
	_ = os.Remove(binaryPath)
	os.Exit(code)
}

// runCmd executes the kubesage binary and returns stdout, stderr, and exit code.
func runCmd(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(binaryPath, args...)
	var out, errOut strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errOut

	err := cmd.Run()
	stdout = out.String()
	stderr = errOut.String()

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			t.Logf("command error: %v", err)
		}
	}
	return
}

func TestAnalyze_BadManifest(t *testing.T) {
	path := filepath.Join(testdataDir, "bad-deployment.yaml")
	stdout, _, code := runCmd(t, "analyze", path)

	// Bad manifest has HIGH issues → exit 1.
	if code != 1 {
		t.Errorf("expected exit code 1, got %d\nstdout: %s", code, stdout)
	}
	if !strings.Contains(stdout, "no-latest-tag") {
		t.Errorf("expected no-latest-tag issue in output\nstdout: %s", stdout)
	}
}

func TestAnalyze_CleanManifest(t *testing.T) {
	path := filepath.Join(testdataDir, "clean-deployment.yaml")
	stdout, _, code := runCmd(t, "analyze", path)

	if code != 0 {
		t.Errorf("expected exit code 0 for clean manifest, got %d\nstdout: %s", code, stdout)
	}
	if !strings.Contains(stdout, "No issues found") {
		t.Errorf("expected 'No issues found' for clean manifest\nstdout: %s", stdout)
	}
}

func TestAnalyze_JSONOutput(t *testing.T) {
	path := filepath.Join(testdataDir, "bad-deployment.yaml")
	stdout, _, _ := runCmd(t, "analyze", "--output-format", "json", path)

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Fatalf("invalid JSON output: %v\nraw: %s", err, stdout)
	}

	if _, ok := result["issues"]; !ok {
		t.Errorf("expected 'issues' field in JSON output\nstdout: %s", stdout)
	}
	total, ok := result["total"]
	if !ok {
		t.Errorf("expected 'total' field in JSON output\nstdout: %s", stdout)
	} else if total.(float64) == 0 {
		t.Errorf("expected total > 0 for bad manifest, got 0\nstdout: %s", stdout)
	}
}

func TestAnalyze_YAMLOutput(t *testing.T) {
	path := filepath.Join(testdataDir, "bad-deployment.yaml")
	stdout, _, _ := runCmd(t, "analyze", "--output-format", "yaml", path)

	if !strings.Contains(stdout, "issues:") {
		t.Errorf("expected 'issues:' key in YAML output\nstdout: %s", stdout)
	}
	if !strings.Contains(stdout, "total:") {
		t.Errorf("expected 'total:' key in YAML output\nstdout: %s", stdout)
	}
}
