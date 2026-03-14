package e2e

import (
	"strings"
	"testing"
)

func TestWatch_Help(t *testing.T) {
	stdout, _, code := runCmd(t, "watch", "--help")

	if code != 0 {
		t.Fatalf("expected exit code 0 for --help, got %d", code)
	}

	for _, want := range []string{"--namespace", "--deployment", "--kubeconfig", "--remediate", "--auto-remediate"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("expected %q in --help output\nstdout: %s", want, stdout)
		}
	}
}

func TestWatch_InvalidKubeconfig(t *testing.T) {
	_, stderr, code := runCmd(t, "watch", "--kubeconfig", "/nonexistent/kubeconfig.yaml")

	if code == 0 {
		t.Fatal("expected non-zero exit code with invalid kubeconfig")
	}
	if !strings.Contains(stderr, "connecting to cluster") {
		t.Errorf("expected 'connecting to cluster' in stderr\nstderr: %s", stderr)
	}
}

func TestWatch_FlagShorthands(t *testing.T) {
	stdout, _, code := runCmd(t, "watch", "--help")

	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.Contains(stdout, "output-format") {
		t.Errorf("expected inherited --output-format flag in help\nstdout: %s", stdout)
	}
}

func TestWatch_DefaultNamespaceInHelp(t *testing.T) {
	stdout, _, code := runCmd(t, "watch", "--help")

	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.Contains(stdout, "default") {
		t.Errorf("expected default value 'default' for --namespace in help\nstdout: %s", stdout)
	}
}
