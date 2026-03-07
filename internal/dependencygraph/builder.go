package dependencygraph

import (
	"fmt"

	"KubeSage/internal/manifest"
)

// BuildGraph constructs a dependency graph from a slice of parsed manifests.
// Each manifest becomes a node; edges are inferred from selectors, references, and volume mounts.
func BuildGraph(manifests []manifest.ParsedManifest) *Graph {
	g := NewGraph()

	for _, m := range manifests {
		g.AddNode(nodeFor(m))
	}

	for i := range manifests {
		m := &manifests[i]
		switch m.Kind {
		case "Service":
			addServiceEdges(g, m, manifests)
		case "Ingress":
			addIngressEdges(g, m, manifests)
		case "Deployment", "StatefulSet", "DaemonSet", "ReplicaSet", "Job":
			addWorkloadEdges(g, m)
		}
	}

	return g
}

func nodeFor(m manifest.ParsedManifest) Node {
	return Node{Kind: m.Kind, Name: m.Name, Namespace: m.Namespace}
}

// addServiceEdges adds Service -[selects]-> Deployment/Pod edges by matching spec.selector labels.
func addServiceEdges(g *Graph, svc *manifest.ParsedManifest, all []manifest.ParsedManifest) {
	selector := nestedStringMap(svc.Raw, "spec", "selector")
	if len(selector) == 0 {
		return
	}
	for _, m := range all {
		if m.Kind != "Deployment" && m.Kind != "StatefulSet" && m.Kind != "DaemonSet" &&
			m.Kind != "ReplicaSet" && m.Kind != "Pod" {
			continue
		}
		if m.Namespace != svc.Namespace {
			continue
		}
		var podLabels map[string]string
		if m.Kind == "Pod" {
			podLabels = nestedStringMap(m.Raw, "metadata", "labels")
		} else {
			podLabels = nestedStringMap(m.Raw, "spec", "template", "metadata", "labels")
		}
		if labelsMatch(selector, podLabels) {
			g.AddEdge(Edge{
				From:   nodeFor(*svc),
				To:     nodeFor(m),
				Type:   EdgeSelects,
				Reason: fmt.Sprintf("Service selector matches %s/%s labels", m.Kind, m.Name),
			})
		}
	}
}

// addIngressEdges adds Ingress -[depends_on]-> Service edges via backend service names.
func addIngressEdges(g *Graph, ing *manifest.ParsedManifest, all []manifest.ParsedManifest) {
	serviceNames := ingressBackendServices(ing.Raw)
	for _, svcName := range serviceNames {
		target := Node{Kind: "Service", Name: svcName, Namespace: ing.Namespace}
		g.AddEdge(Edge{
			From:   nodeFor(*ing),
			To:     target,
			Type:   EdgeDependsOn,
			Reason: fmt.Sprintf("Ingress backend references Service/%s", svcName),
		})
	}
}

// addWorkloadEdges adds Deployment/StatefulSet -[references]-> ConfigMap/Secret edges.
func addWorkloadEdges(g *Graph, wl *manifest.ParsedManifest) {
	podSpec := podSpecFrom(wl.Raw, wl.Kind)
	if podSpec == nil {
		return
	}

	from := nodeFor(*wl)

	for _, cm := range envFromRefs(podSpec, "configMapRef") {
		g.AddEdge(Edge{
			From:   from,
			To:     Node{Kind: "ConfigMap", Name: cm, Namespace: wl.Namespace},
			Type:   EdgeReferences,
			Reason: fmt.Sprintf("envFrom configMapRef: %s", cm),
		})
	}
	for _, sec := range envFromRefs(podSpec, "secretRef") {
		g.AddEdge(Edge{
			From:   from,
			To:     Node{Kind: "Secret", Name: sec, Namespace: wl.Namespace},
			Type:   EdgeReferences,
			Reason: fmt.Sprintf("envFrom secretRef: %s", sec),
		})
	}

	volumes, _ := podSpec["volumes"].([]interface{})
	for _, v := range volumes {
		vol, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		if cm, ok := nestedString(vol, "configMap", "name"); ok {
			g.AddEdge(Edge{
				From:   from,
				To:     Node{Kind: "ConfigMap", Name: cm, Namespace: wl.Namespace},
				Type:   EdgeReferences,
				Reason: fmt.Sprintf("volume configMap: %s", cm),
			})
		}
		if sec, ok := nestedString(vol, "secret", "secretName"); ok {
			g.AddEdge(Edge{
				From:   from,
				To:     Node{Kind: "Secret", Name: sec, Namespace: wl.Namespace},
				Type:   EdgeReferences,
				Reason: fmt.Sprintf("volume secret: %s", sec),
			})
		}
	}

	ips, _ := podSpec["imagePullSecrets"].([]interface{})
	for _, item := range ips {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if name, ok := m["name"].(string); ok && name != "" {
			g.AddEdge(Edge{
				From:   from,
				To:     Node{Kind: "Secret", Name: name, Namespace: wl.Namespace},
				Type:   EdgeReferences,
				Reason: fmt.Sprintf("imagePullSecrets: %s", name),
			})
		}
	}

	containers, _ := podSpec["containers"].([]interface{})
	for _, c := range containers {
		container, ok := c.(map[string]interface{})
		if !ok {
			continue
		}
		envVars, _ := container["env"].([]interface{})
		for _, ev := range envVars {
			envVar, ok := ev.(map[string]interface{})
			if !ok {
				continue
			}
			vf, _ := envVar["valueFrom"].(map[string]interface{})
			if vf == nil {
				continue
			}
			if cm, ok := nestedString(vf, "configMapKeyRef", "name"); ok {
				g.AddEdge(Edge{
					From:   from,
					To:     Node{Kind: "ConfigMap", Name: cm, Namespace: wl.Namespace},
					Type:   EdgeReferences,
					Reason: fmt.Sprintf("env valueFrom configMapKeyRef: %s", cm),
				})
			}
			if sec, ok := nestedString(vf, "secretKeyRef", "name"); ok {
				g.AddEdge(Edge{
					From:   from,
					To:     Node{Kind: "Secret", Name: sec, Namespace: wl.Namespace},
					Type:   EdgeReferences,
					Reason: fmt.Sprintf("env valueFrom secretKeyRef: %s", sec),
				})
			}
		}
	}
}

// --- helpers ---

func podSpecFrom(raw map[string]interface{}, kind string) map[string]interface{} {
	switch kind {
	case "Pod":
		return nestedMap(raw, "spec")
	default:
		return nestedMap(raw, "spec", "template", "spec")
	}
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

func nestedString(obj map[string]interface{}, keys ...string) (string, bool) {
	cur := obj
	for i, k := range keys {
		if i == len(keys)-1 {
			v, ok := cur[k]
			if !ok {
				return "", false
			}
			s, ok := v.(string)
			return s, ok
		}
		next, ok := cur[k].(map[string]interface{})
		if !ok {
			return "", false
		}
		cur = next
	}
	return "", false
}

func nestedStringMap(obj map[string]interface{}, keys ...string) map[string]string {
	cur := obj
	for i, k := range keys {
		if i == len(keys)-1 {
			v, ok := cur[k]
			if !ok {
				return nil
			}
			raw, ok := v.(map[string]interface{})
			if !ok {
				return nil
			}
			result := make(map[string]string, len(raw))
			for rk, rv := range raw {
				if s, ok := rv.(string); ok {
					result[rk] = s
				}
			}
			return result
		}
		next, ok := cur[k].(map[string]interface{})
		if !ok {
			return nil
		}
		cur = next
	}
	return nil
}

// labelsMatch returns true when all selector entries are present in labels.
func labelsMatch(selector, labels map[string]string) bool {
	if len(selector) == 0 {
		return false
	}
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}

// envFromRefs returns all ConfigMap or Secret names referenced via envFrom.
func envFromRefs(podSpec map[string]interface{}, refType string) []string {
	containers, _ := podSpec["containers"].([]interface{})
	var names []string
	for _, c := range containers {
		container, ok := c.(map[string]interface{})
		if !ok {
			continue
		}
		envFrom, _ := container["envFrom"].([]interface{})
		for _, ef := range envFrom {
			entry, ok := ef.(map[string]interface{})
			if !ok {
				continue
			}
			ref, _ := entry[refType].(map[string]interface{})
			if ref == nil {
				continue
			}
			if name, ok := ref["name"].(string); ok && name != "" {
				names = append(names, name)
			}
		}
	}
	return names
}

// ingressBackendServices extracts all backend service names from an Ingress raw map.
func ingressBackendServices(raw map[string]interface{}) []string {
	var names []string

	spec := nestedMap(raw, "spec")
	if spec == nil {
		return names
	}

	rules, _ := spec["rules"].([]interface{})
	for _, r := range rules {
		rule, ok := r.(map[string]interface{})
		if !ok {
			continue
		}
		http, _ := rule["http"].(map[string]interface{})
		if http == nil {
			continue
		}
		paths, _ := http["paths"].([]interface{})
		for _, p := range paths {
			path, ok := p.(map[string]interface{})
			if !ok {
				continue
			}

			if name, ok := nestedString(path, "backend", "service", "name"); ok {
				names = append(names, name)
			}

			if name, ok := nestedString(path, "backend", "serviceName"); ok {
				names = append(names, name)
			}
		}
	}

	if name, ok := nestedString(raw, "spec", "defaultBackend", "service", "name"); ok {
		names = append(names, name)
	}

	return names
}
