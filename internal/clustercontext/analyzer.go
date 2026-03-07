package clustercontext

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"KubeSage/internal/manifest"
	"KubeSage/pkg/kube"
)

// AnalyzeClusterContext runs all cluster-aware checks against a live cluster.
func AnalyzeClusterContext(ctx context.Context, client *kube.Client, manifests []manifest.ParsedManifest) (*ClusterAnalysis, error) {
	analysis := &ClusterAnalysis{}

	namespace := "default"
	for _, m := range manifests {
		if m.Namespace != "" {
			namespace = m.Namespace
			break
		}
	}

	analysis.Checks = append(analysis.Checks, checkNamespace(ctx, client, namespace))
	analysis.Checks = append(analysis.Checks, checkNodeCapacity(ctx, client, manifests)...)
	analysis.Checks = append(analysis.Checks, checkResourceQuota(ctx, client, namespace, manifests)...)
	analysis.Checks = append(analysis.Checks, checkImagePullSecrets(ctx, client, namespace, manifests)...)

	return analysis, nil
}

func checkNamespace(ctx context.Context, client *kube.Client, namespace string) ClusterCheck {
	_, err := client.GetNamespace(ctx, namespace)
	if err != nil {
		return ClusterCheck{
			Name:    "namespace-exists",
			Status:  "fail",
			Message: fmt.Sprintf("namespace %q does not exist or is not accessible: %v", namespace, err),
		}
	}
	return ClusterCheck{
		Name:    "namespace-exists",
		Status:  "pass",
		Message: fmt.Sprintf("namespace %q exists", namespace),
	}
}

func checkNodeCapacity(ctx context.Context, client *kube.Client, manifests []manifest.ParsedManifest) []ClusterCheck {
	nodes, err := client.ListNodes(ctx)
	if err != nil {
		return []ClusterCheck{{
			Name:    "node-capacity",
			Status:  "warn",
			Message: fmt.Sprintf("could not list nodes: %v", err),
		}}
	}

	// Find max single-node allocatable CPU and memory.
	maxCPU := resource.NewMilliQuantity(0, resource.DecimalSI)
	maxMem := resource.NewQuantity(0, resource.BinarySI)
	for _, node := range nodes {
		if cpu, ok := node.Status.Allocatable[corev1.ResourceCPU]; ok {
			if cpu.Cmp(*maxCPU) > 0 {
				cp := cpu.DeepCopy()
				maxCPU = &cp
			}
		}
		if mem, ok := node.Status.Allocatable[corev1.ResourceMemory]; ok {
			if mem.Cmp(*maxMem) > 0 {
				cp := mem.DeepCopy()
				maxMem = &cp
			}
		}
	}

	var checks []ClusterCheck
	for _, m := range manifests {
		containers := containersFrom(m)
		for _, c := range containers {
			req, _ := c["resources"].(map[string]interface{})
			if req == nil {
				continue
			}
			requests, _ := req["requests"].(map[string]interface{})
			if requests == nil {
				continue
			}

			if cpuStr, ok := requests["cpu"].(string); ok && cpuStr != "" {
				q, err := resource.ParseQuantity(cpuStr)
				if err == nil && q.Cmp(*maxCPU) > 0 {
					checks = append(checks, ClusterCheck{
						Name:   "node-capacity",
						Status: "fail",
						Message: fmt.Sprintf(
							"%s/%s: CPU request (%s) exceeds largest node allocatable (%s)",
							m.Kind, m.Name, cpuStr, maxCPU.String()),
					})
				}
			}

			if memStr, ok := requests["memory"].(string); ok && memStr != "" {
				q, err := resource.ParseQuantity(memStr)
				if err == nil && q.Cmp(*maxMem) > 0 {
					checks = append(checks, ClusterCheck{
						Name:   "node-capacity",
						Status: "fail",
						Message: fmt.Sprintf(
							"%s/%s: memory request (%s) exceeds largest node allocatable (%s)",
							m.Kind, m.Name, memStr, maxMem.String()),
					})
				}
			}
		}
	}

	if len(checks) == 0 {
		checks = append(checks, ClusterCheck{
			Name:    "node-capacity",
			Status:  "pass",
			Message: "all resource requests fit within node capacity",
		})
	}
	return checks
}

// checkResourceQuota compares manifest requests against remaining quota headroom.
func checkResourceQuota(ctx context.Context, client *kube.Client, namespace string, manifests []manifest.ParsedManifest) []ClusterCheck {
	quotas, err := client.ListResourceQuotas(ctx, namespace)
	if err != nil {
		return []ClusterCheck{{
			Name:    "resource-quota",
			Status:  "warn",
			Message: fmt.Sprintf("could not list resource quotas: %v", err),
		}}
	}
	if len(quotas) == 0 {
		return []ClusterCheck{{
			Name:    "resource-quota",
			Status:  "pass",
			Message: "no resource quotas defined in namespace",
		}}
	}

	// Sum up requested CPU and memory across all manifests.
	totalCPU := resource.NewMilliQuantity(0, resource.DecimalSI)
	totalMem := resource.NewQuantity(0, resource.BinarySI)
	for _, m := range manifests {
		for _, c := range containersFrom(m) {
			req, _ := c["resources"].(map[string]interface{})
			if req == nil {
				continue
			}
			requests, _ := req["requests"].(map[string]interface{})
			if cpuStr, ok := requests["cpu"].(string); ok {
				if q, err := resource.ParseQuantity(cpuStr); err == nil {
					totalCPU.Add(q)
				}
			}
			if memStr, ok := requests["memory"].(string); ok {
				if q, err := resource.ParseQuantity(memStr); err == nil {
					totalMem.Add(q)
				}
			}
		}
	}

	var checks []ClusterCheck
	for _, quota := range quotas {
		hard := quota.Status.Hard
		used := quota.Status.Used

		for resourceName, hardLimit := range hard {
			usedAmt := used[resourceName]
			remaining := hardLimit.DeepCopy()
			remaining.Sub(usedAmt)

			var needed resource.Quantity
			switch resourceName {
			case corev1.ResourceRequestsCPU, corev1.ResourceCPU:
				needed = totalCPU.DeepCopy()
			case corev1.ResourceRequestsMemory, corev1.ResourceMemory:
				needed = totalMem.DeepCopy()
			default:
				continue
			}

			if needed.Cmp(remaining) > 0 {
				checks = append(checks, ClusterCheck{
					Name:   "resource-quota",
					Status: "fail",
					Message: fmt.Sprintf(
						"quota %q: requested %s %s exceeds remaining headroom %s",
						quota.Name, resourceName, needed.String(), remaining.String()),
				})
			}
		}
	}

	if len(checks) == 0 {
		checks = append(checks, ClusterCheck{
			Name:    "resource-quota",
			Status:  "pass",
			Message: "resource requests fit within quota headroom",
		})
	}
	return checks
}

func checkImagePullSecrets(ctx context.Context, client *kube.Client, namespace string, manifests []manifest.ParsedManifest) []ClusterCheck {
	secrets, err := client.ListSecrets(ctx, namespace)
	if err != nil {
		return []ClusterCheck{{
			Name:    "image-pull-secrets",
			Status:  "warn",
			Message: fmt.Sprintf("could not list secrets: %v", err),
		}}
	}

	existing := make(map[string]struct{}, len(secrets))
	for _, s := range secrets {
		existing[s.Name] = struct{}{}
	}

	var checks []ClusterCheck
	for _, m := range manifests {
		podSpec := podSpecFrom(m)
		if podSpec == nil {
			continue
		}
		ips, _ := podSpec["imagePullSecrets"].([]interface{})
		for _, item := range ips {
			entry, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			name, _ := entry["name"].(string)
			if name == "" {
				continue
			}
			if _, found := existing[name]; !found {
				checks = append(checks, ClusterCheck{
					Name:   "image-pull-secrets",
					Status: "fail",
					Message: fmt.Sprintf(
						"%s/%s references imagePullSecret %q which does not exist in namespace %q",
						m.Kind, m.Name, name, namespace),
				})
			}
		}
	}

	if len(checks) == 0 {
		checks = append(checks, ClusterCheck{
			Name:    "image-pull-secrets",
			Status:  "pass",
			Message: "all referenced imagePullSecrets exist",
		})
	}
	return checks
}

// --- helpers ---

func podSpecFrom(m manifest.ParsedManifest) map[string]interface{} {
	switch m.Kind {
	case "Pod":
		return nestedMap(m.Raw, "spec")
	default:
		return nestedMap(m.Raw, "spec", "template", "spec")
	}
}

func containersFrom(m manifest.ParsedManifest) []map[string]interface{} {
	podSpec := podSpecFrom(m)
	if podSpec == nil {
		return nil
	}
	cs, _ := podSpec["containers"].([]interface{})
	result := make([]map[string]interface{}, 0, len(cs))
	for _, c := range cs {
		if cm, ok := c.(map[string]interface{}); ok {
			result = append(result, cm)
		}
	}
	return result
}

func nestedMap(obj map[string]interface{}, keys ...string) map[string]interface{} {
	cur := obj
	for _, k := range keys {
		next, ok := cur[k].(map[string]interface{})
		if !ok {
			return nil
		}
		cur = next
	}
	return cur
}
