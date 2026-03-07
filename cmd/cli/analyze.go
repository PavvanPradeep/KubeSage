package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"KubeSage/internal/analyzer"
	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
)

func analyzeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "analyze [files...]",
		Short: "Analyze Kubernetes manifests for configuration issues",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAnalyze(args)
		},
	}
}

func runAnalyze(paths []string) error {
	var allManifests []manifest.ParsedManifest

	for _, path := range paths {
		result, err := manifest.ParseFile(path)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", path, err)
		}
		for _, parseErr := range result.Errors {
			fmt.Fprintf(os.Stderr, "warning: %s: %v\n", path, parseErr)
		}
		allManifests = append(allManifests, result.Manifests...)
	}

	graph := dependencygraph.BuildGraph(allManifests)
	engine := analyzer.NewDefaultAnalyzer(graph)
	issues := engine.Analyze(allManifests)

	if len(issues) == 0 {
		fmt.Println("No issues found.")
		return nil
	}

	printIssues(issues)

	for _, issue := range issues {
		if issue.Severity == rules.SeverityHigh || issue.Severity == rules.SeverityCritical {
			os.Exit(1)
		}
	}
	return nil
}

func printIssues(issues []rules.Issue) {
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
