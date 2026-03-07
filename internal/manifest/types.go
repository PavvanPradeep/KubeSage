package manifest

import "k8s.io/apimachinery/pkg/runtime"

// ParsedManifest holds a single parsed Kubernetes resource.
type ParsedManifest struct {
	APIVersion string
	Kind       string
	Name       string
	Namespace  string
	Raw        map[string]interface{}
	Object     runtime.Object
}

type ParseResult struct {
	Manifests []ParsedManifest
	Errors    []error
}
