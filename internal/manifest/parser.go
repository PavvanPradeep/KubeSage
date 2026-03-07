package manifest

import (
	"bytes"
	"fmt"
	"os"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	sigsyaml "sigs.k8s.io/yaml"
)

// ParseFile reads a YAML file and parses all documents within it.
func ParseFile(path string) (*ParseResult, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", path, err)
	}
	return ParseBytes(data)
}

// ParseBytes parses one or more YAML documents from a byte slice.
func ParseBytes(data []byte) (*ParseResult, error) {
	result := &ParseResult{}

	for _, doc := range splitDocuments(data) {
		doc = bytes.TrimSpace(doc)
		if len(doc) == 0 {
			continue
		}

		pm, err := parseDocument(doc)
		if err != nil {
			result.Errors = append(result.Errors, err)
			continue
		}
		if pm != nil {
			result.Manifests = append(result.Manifests, *pm)
		}
	}

	return result, nil
}

// splitDocuments splits a YAML byte slice on the `---` separator.
func splitDocuments(data []byte) [][]byte {
	// Normalize: handle both "\n---" and "---" at the start of a line.
	normalized := bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	parts := bytes.Split(normalized, []byte("\n---"))
	if len(parts) == 1 {
		// Try splitting on "---\n" at the start (first document marker).
		parts = bytes.Split(normalized, []byte("---\n"))
	}
	return parts
}

// parseDocument unmarshals a single YAML document into a ParsedManifest.
func parseDocument(data []byte) (*ParsedManifest, error) {
	var raw map[string]interface{}
	if err := sigsyaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}
	if len(raw) == 0 {
		return nil, nil
	}

	u := &unstructured.Unstructured{Object: raw}

	return &ParsedManifest{
		APIVersion: u.GetAPIVersion(),
		Kind:       u.GetKind(),
		Name:       u.GetName(),
		Namespace:  u.GetNamespace(),
		Raw:        raw,
		Object:     u,
	}, nil
}
