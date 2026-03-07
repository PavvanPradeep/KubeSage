package rules_test

import (
	"testing"

	"KubeSage/internal/analyzer/rules"
)

func TestRunAsRoot_RunAsUserZero(t *testing.T) {
	r := &rules.RunAsRoot{}
	sc := map[string]interface{}{"runAsUser": int64(0)}
	issues := r.Check(ptr(deploymentWithSecCtx(sc)))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue for runAsUser=0, got %d", len(issues))
	}
}

func TestRunAsRoot_RunAsNonRootFalse(t *testing.T) {
	r := &rules.RunAsRoot{}
	sc := map[string]interface{}{"runAsNonRoot": false}
	issues := r.Check(ptr(deploymentWithSecCtx(sc)))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue for runAsNonRoot=false, got %d", len(issues))
	}
}

func TestRunAsRoot_RunAsNonRootTrue(t *testing.T) {
	r := &rules.RunAsRoot{}
	sc := map[string]interface{}{"runAsNonRoot": true, "runAsUser": int64(1000)}
	issues := r.Check(ptr(deploymentWithSecCtx(sc)))
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %d", len(issues))
	}
}

func TestRunAsRoot_NoSecCtx(t *testing.T) {
	r := &rules.RunAsRoot{}
	issues := r.Check(ptr(deploymentWithSecCtx(nil)))
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue for missing securityContext, got %d", len(issues))
	}
}
