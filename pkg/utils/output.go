package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"KubeSage/pkg/rules"
	"sigs.k8s.io/yaml"
)

// AnalysisOutput wraps issues for structured (JSON/YAML) output.
type AnalysisOutput struct {
	Issues []rules.Issue `json:"issues"`
	Total  int           `json:"total"`
}

// FormatTable prints issues to stdout in human-readable format.
func FormatTable(issues []rules.Issue) {
	for _, issue := range issues {
		fmt.Printf("[%s] %s\n", issue.Severity, issue.Rule)
		if issue.Resource != "" {
			fmt.Printf("  Resource: %s\n", issue.Resource)
		}
		if issue.Field != "" {
			fmt.Printf("  Field:    %s\n", issue.Field)
		}
		if issue.Message != "" {
			fmt.Printf("  Message:  %s\n", issue.Message)
		}
		if issue.Suggestion != "" {
			fmt.Printf("  Fix:      %s\n", issue.Suggestion)
		}
		fmt.Println()
	}
}

// PrintJSON serializes v as indented JSON to w.
func PrintJSON(w io.Writer, v interface{}) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// PrintYAML serializes v as YAML to w.
func PrintYAML(w io.Writer, v interface{}) error {
	out, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	_, err = w.Write(out)
	return err
}

// WriteOutput dispatches to the correct format. textFn is called for "text";
// for "json" and "yaml" the structured value v is serialized to stdout.
func WriteOutput(format string, v interface{}, textFn func()) error {
	switch format {
	case "json":
		return PrintJSON(os.Stdout, v)
	case "yaml":
		return PrintYAML(os.Stdout, v)
	default:
		if textFn != nil {
			textFn()
		}
		return nil
	}
}
