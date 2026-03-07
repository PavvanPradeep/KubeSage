package rules

import "KubeSage/internal/manifest"

// getContainers returns the list of container maps for a manifest.
func getContainers(m *manifest.ParsedManifest) []map[string]interface{} {
	var containers []interface{}

	switch m.Kind {
	case "Pod":
		containers = nestedSlice(m.Raw, "spec", "containers")
	case "Deployment", "StatefulSet", "ReplicaSet", "DaemonSet":
		containers = nestedSlice(m.Raw, "spec", "template", "spec", "containers")
	case "Job", "CronJob":
		containers = nestedSlice(m.Raw, "spec", "template", "spec", "containers")
	default:
		return nil
	}

	result := make([]map[string]interface{}, 0, len(containers))
	for _, c := range containers {
		if cm, ok := c.(map[string]interface{}); ok {
			result = append(result, cm)
		}
	}
	return result
}

// nestedSlice walks a nested map by keys and returns the []interface{} at the leaf.
func nestedSlice(obj map[string]interface{}, keys ...string) []interface{} {
	current := obj
	for i, k := range keys {
		if i == len(keys)-1 {
			if v, ok := current[k]; ok {
				if s, ok := v.([]interface{}); ok {
					return s
				}
			}
			return nil
		}
		next, ok := current[k].(map[string]interface{})
		if !ok {
			return nil
		}
		current = next
	}
	return nil
}

// nestedMap walks a nested map by keys and returns the map at the leaf.
func nestedMap(obj map[string]interface{}, keys ...string) map[string]interface{} {
	current := obj
	for _, k := range keys {
		next, ok := current[k].(map[string]interface{})
		if !ok {
			return nil
		}
		current = next
	}
	return current
}

// nestedVal returns the value at a dotted path in a nested map.
func nestedBool(obj map[string]interface{}, keys ...string) (bool, bool) {
	current := obj
	for i, k := range keys {
		if i == len(keys)-1 {
			v, ok := current[k]
			if !ok {
				return false, false
			}
			b, ok := v.(bool)
			return b, ok
		}
		next, ok := current[k].(map[string]interface{})
		if !ok {
			return false, false
		}
		current = next
	}
	return false, false
}

// nestedStringMap walks a nested map and returns a map[string]string at the leaf.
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

// nestedInt64 retrieves an int64 at a nested path.
func nestedInt64(obj map[string]interface{}, keys ...string) (int64, bool) {
	current := obj
	for i, k := range keys {
		if i == len(keys)-1 {
			v, ok := current[k]
			if !ok {
				return 0, false
			}
			switch n := v.(type) {
			case int64:
				return n, true
			case float64:
				return int64(n), true
			case int:
				return int64(n), true
			}
			return 0, false
		}
		next, ok := current[k].(map[string]interface{})
		if !ok {
			return 0, false
		}
		current = next
	}
	return 0, false
}
