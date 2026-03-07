package manifest

import (
	"testing"
)

func TestParseFile_SingleDocument(t *testing.T) {
	result, err := ParseFile("testdata/deployment.yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Errors) > 0 {
		t.Fatalf("unexpected parse errors: %v", result.Errors)
	}
	if len(result.Manifests) != 1 {
		t.Fatalf("expected 1 manifest, got %d", len(result.Manifests))
	}

	m := result.Manifests[0]
	if m.Kind != "Deployment" {
		t.Errorf("expected Kind=Deployment, got %q", m.Kind)
	}
	if m.APIVersion != "apps/v1" {
		t.Errorf("expected APIVersion=apps/v1, got %q", m.APIVersion)
	}
	if m.Name != "nginx" {
		t.Errorf("expected Name=nginx, got %q", m.Name)
	}
	if m.Namespace != "default" {
		t.Errorf("expected Namespace=default, got %q", m.Namespace)
	}
	if m.Object == nil {
		t.Error("expected Object to be non-nil")
	}
	if m.Raw == nil {
		t.Error("expected Raw to be non-nil")
	}
}

func TestParseFile_MultiDocument(t *testing.T) {
	result, err := ParseFile("testdata/multi-doc.yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Errors) > 0 {
		t.Fatalf("unexpected parse errors: %v", result.Errors)
	}
	if len(result.Manifests) != 2 {
		t.Fatalf("expected 2 manifests, got %d", len(result.Manifests))
	}

	kinds := map[string]bool{}
	for _, m := range result.Manifests {
		kinds[m.Kind] = true
	}
	if !kinds["Deployment"] {
		t.Error("expected a Deployment manifest")
	}
	if !kinds["Service"] {
		t.Error("expected a Service manifest")
	}
}

func TestParseFile_InvalidYAML(t *testing.T) {
	result, err := ParseFile("testdata/invalid.yaml")
	if err != nil {
		t.Fatalf("unexpected file-read error: %v", err)
	}
	if len(result.Errors) == 0 {
		t.Fatal("expected parse errors for invalid YAML, got none")
	}
}

func TestParseFile_NotFound(t *testing.T) {
	_, err := ParseFile("testdata/nonexistent.yaml")
	if err == nil {
		t.Fatal("expected an error for a missing file, got nil")
	}
}

func TestParseBytes_UnknownKind(t *testing.T) {
	yaml := []byte(`
		apiVersion: custom.io/v1
		kind: MyCustomResource
		metadata:
		name: my-resource
		namespace: prod
		spec:
		foo: bar
	`)
	result, err := ParseBytes(yaml)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Errors) > 0 {
		t.Fatalf("unexpected parse errors: %v", result.Errors)
	}
	if len(result.Manifests) != 1 {
		t.Fatalf("expected 1 manifest, got %d", len(result.Manifests))
	}

	m := result.Manifests[0]
	if m.Kind != "MyCustomResource" {
		t.Errorf("expected Kind=MyCustomResource, got %q", m.Kind)
	}
	if m.Name != "my-resource" {
		t.Errorf("expected Name=my-resource, got %q", m.Name)
	}
}

func TestParseBytes_EmptyInput(t *testing.T) {
	result, err := ParseBytes([]byte(""))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Manifests) != 0 {
		t.Errorf("expected 0 manifests for empty input, got %d", len(result.Manifests))
	}
}

func TestParseBytes_OnlyDocumentSeparator(t *testing.T) {
	result, err := ParseBytes([]byte("---\n---\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Manifests) != 0 {
		t.Errorf("expected 0 manifests for separator-only input, got %d", len(result.Manifests))
	}
}
