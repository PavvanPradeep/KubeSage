package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"KubeSage/internal/manifest"
	"sigs.k8s.io/yaml"
)

// yamlRuleDef is the on-disk YAML format for a rule definition.
type yamlRuleDef struct {
	Rule        string     `yaml:"rule"`
	Detect      detectSpec `yaml:"detect"`
	Severity    string     `yaml:"severity"`
	Explanation string     `yaml:"explanation"`
	Suggestion  string     `yaml:"suggestion"`
}

type detectSpec struct {
	Field   string `yaml:"field"`
	Pattern string `yaml:"pattern"`
}

// yamlRule implements Rule using a compiled regex applied to a manifest field path.
type yamlRule struct {
	def   yamlRuleDef
	regex *regexp.Regexp
	sev   Severity
}

func (r *yamlRule) Name() string        { return r.def.Rule }
func (r *yamlRule) Description() string { return r.def.Explanation }
func (r *yamlRule) Severity() Severity  { return r.sev }

func (r *yamlRule) Check(m *manifest.ParsedManifest) []Issue {
	parts := strings.Split(r.def.Detect.Field, ".")
	values := extractFields(m.Raw, parts)

	var issues []Issue
	for _, v := range values {
		if r.regex.MatchString(v) {
			issues = append(issues, Issue{
				Rule:       r.def.Rule,
				Severity:   r.sev,
				Resource:   m.Kind + "/" + m.Name,
				Field:      r.def.Detect.Field,
				Message:    r.def.Explanation,
				Suggestion: r.def.Suggestion,
			})
			break // one issue per manifest per rule
		}
	}
	return issues
}

// LoadYAMLRules loads all *.yaml rule definitions from dir.
func LoadYAMLRules(dir string) ([]Rule, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading rules dir %s: %w", dir, err)
	}

	var loaded []Rule
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".yaml" {
			continue
		}
		r, err := loadYAMLRuleFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		loaded = append(loaded, r)
	}
	return loaded, nil
}

func loadYAMLRuleFile(path string) (*yamlRule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading rule file %s: %w", path, err)
	}

	var def yamlRuleDef
	if err := yaml.Unmarshal(data, &def); err != nil {
		return nil, fmt.Errorf("parsing rule file %s: %w", path, err)
	}
	if def.Rule == "" || def.Detect.Pattern == "" {
		return nil, fmt.Errorf("rule file %s missing required fields 'rule' or 'detect.pattern'", path)
	}

	re, err := regexp.Compile(def.Detect.Pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid pattern in %s: %w", path, err)
	}

	return &yamlRule{def: def, regex: re, sev: parseSeverity(def.Severity)}, nil
}

// parseSeverity converts a string to Severity, defaulting to SeverityMedium.
func parseSeverity(s string) Severity {
	switch strings.ToUpper(s) {
	case "LOW":
		return SeverityLow
	case "HIGH":
		return SeverityHigh
	case "CRITICAL":
		return SeverityCritical
	default:
		return SeverityMedium
	}
}

// extractFields recursively traverses raw manifest data following a dotted path.
// A segment ending in "[*]" iterates over all elements of a slice.
func extractFields(data interface{}, parts []string) []string {
	if len(parts) == 0 {
		if s, ok := data.(string); ok {
			return []string{s}
		}
		return nil
	}

	part := parts[0]
	rest := parts[1:]

	if strings.HasSuffix(part, "[*]") {
		key := strings.TrimSuffix(part, "[*]")
		var arr interface{}
		if key == "" {
			arr = data
		} else {
			m, ok := data.(map[string]interface{})
			if !ok {
				return nil
			}
			arr = m[key]
		}
		slice, ok := arr.([]interface{})
		if !ok {
			return nil
		}
		var result []string
		for _, elem := range slice {
			result = append(result, extractFields(elem, rest)...)
		}
		return result
	}

	m, ok := data.(map[string]interface{})
	if !ok {
		return nil
	}
	return extractFields(m[part], rest)
}
