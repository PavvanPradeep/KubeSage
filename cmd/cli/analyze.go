package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"

	"KubeSage/internal/analyzer"
	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
	"KubeSage/pkg/rules"
	"KubeSage/pkg/utils"
)

func analyzeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "analyze [files...]",
		Short: "Analyze Kubernetes manifests for configuration issues",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			format, _ := cmd.Flags().GetString("output-format")
			rulesDir, _ := cmd.Flags().GetString("rules-dir")
			return runAnalyze(args, format, rulesDir)
		},
	}
	cmd.Flags().String("rules-dir", "", "Directory of YAML rule definitions to load in addition to built-in rules")
	return cmd
}

func runAnalyze(paths []string, format, rulesDir string) error {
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

	// Load and register any extra YAML-defined rules from the specified directory.
	if rulesDir != "" {
		extra, err := rules.LoadYAMLRules(rulesDir)
		if err != nil {
			return fmt.Errorf("loading rules from %s: %w", rulesDir, err)
		}
		for _, r := range extra {
			engine.Register(r)
			slog.Info("loaded custom rule", "name", r.Name())
		}
	}

	issues := engine.Analyze(allManifests)

	// Apply config: drop disabled rules and honour severity overrides.
	issues = globalCfg.FilterIssues(issues)
	issues = globalCfg.ApplySeverityOverrides(issues)

	output := utils.AnalysisOutput{Issues: issues, Total: len(issues)}

	if len(issues) == 0 {
		if format == "json" || format == "yaml" {
			return utils.WriteOutput(format, output, nil)
		}
		fmt.Println("No issues found.")
		return nil
	}

	if err := utils.WriteOutput(format, output, func() { utils.FormatTable(issues) }); err != nil {
		return err
	}

	for _, issue := range issues {
		if issue.Severity == rules.SeverityHigh || issue.Severity == rules.SeverityCritical {
			os.Exit(1)
		}
	}
	return nil
}
