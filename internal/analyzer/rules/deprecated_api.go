package rules

import (
	"fmt"

	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

// deprecatedAPIs maps deprecated apiVersion+kind pairs to their replacement.
var deprecatedAPIs = map[string]string{
	"extensions/v1beta1/Deployment":            "apps/v1",
	"extensions/v1beta1/DaemonSet":             "apps/v1",
	"extensions/v1beta1/ReplicaSet":            "apps/v1",
	"extensions/v1beta1/StatefulSet":           "apps/v1",
	"extensions/v1beta1/Ingress":               "networking.k8s.io/v1",
	"apps/v1beta1/Deployment":                  "apps/v1",
	"apps/v1beta1/StatefulSet":                 "apps/v1",
	"apps/v1beta2/Deployment":                  "apps/v1",
	"apps/v1beta2/DaemonSet":                   "apps/v1",
	"apps/v1beta2/ReplicaSet":                  "apps/v1",
	"apps/v1beta2/StatefulSet":                 "apps/v1",
	"networking.k8s.io/v1beta1/Ingress":        "networking.k8s.io/v1",
	"rbac.authorization.k8s.io/v1beta1/Role":              "rbac.authorization.k8s.io/v1",
	"rbac.authorization.k8s.io/v1beta1/ClusterRole":       "rbac.authorization.k8s.io/v1",
	"rbac.authorization.k8s.io/v1beta1/RoleBinding":       "rbac.authorization.k8s.io/v1",
	"rbac.authorization.k8s.io/v1beta1/ClusterRoleBinding": "rbac.authorization.k8s.io/v1",
	"apiextensions.k8s.io/v1beta1/CustomResourceDefinition": "apiextensions.k8s.io/v1",
}

type DeprecatedAPI struct{}

func (r *DeprecatedAPI) Name() string        { return "deprecated-api" }
func (r *DeprecatedAPI) Description() string { return "Manifest uses a deprecated Kubernetes API version" }
func (r *DeprecatedAPI) Severity() rules.Severity { return rules.SeverityHigh }

func (r *DeprecatedAPI) Check(m *manifest.ParsedManifest) []rules.Issue {
	key := fmt.Sprintf("%s/%s", m.APIVersion, m.Kind)
	if replacement, deprecated := deprecatedAPIs[key]; deprecated {
		return []rules.Issue{{
			Rule:       r.Name(),
			Severity:   r.Severity(),
			Resource:   fmt.Sprintf("%s/%s", m.Kind, m.Name),
			Field:      "apiVersion",
			Message:    fmt.Sprintf("apiVersion %q is deprecated for %s", m.APIVersion, m.Kind),
			Suggestion: fmt.Sprintf("Use apiVersion %q instead", replacement),
		}}
	}
	return nil
}
