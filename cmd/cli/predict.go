package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"KubeSage/internal/analyzer"
	"KubeSage/internal/clustercontext"
	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
	"KubeSage/internal/prediction"
	"KubeSage/pkg/kube"
	"KubeSage/pkg/utils"
)

func predictCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "predict [files...]",
		Short: "Predict deployment risk before applying manifests",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			kubeconfig, _ := cmd.Flags().GetString("kubeconfig")
			format, _ := cmd.Flags().GetString("output-format")
			return runPredict(args, kubeconfig, format)
		},
	}
	cmd.Flags().String("kubeconfig", "", "Path to kubeconfig file")
	return cmd
}

func runPredict(paths []string, kubeconfig, format string) error {
	ctx := context.Background()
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

	// Static analysis.
	graph := dependencygraph.BuildGraph(allManifests)
	engine := analyzer.NewDefaultAnalyzer(graph)
	issues := engine.Analyze(allManifests)

	// Apply config filtering and severity overrides before feeding into prediction.
	issues = globalCfg.FilterIssues(issues)
	issues = globalCfg.ApplySeverityOverrides(issues)

	// Broken dependency edges.
	brokenEdges := graph.FindBrokenEdges()

	// Cluster context (optional — requires a reachable cluster).
	var clusterChecks []clustercontext.ClusterCheck
	if kubeconfig != "" || os.Getenv("KUBECONFIG") != "" {
		client, err := kube.NewClientFromFlags()
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: could not connect to cluster: %v\n", err)
		} else {
			analysis, err := clustercontext.AnalyzeClusterContext(ctx, client, allManifests)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: cluster context analysis failed: %v\n", err)
			} else {
				clusterChecks = analysis.Checks
			}
		}
	}

	result := prediction.Predict(issues, brokenEdges, clusterChecks)

	if err := utils.WriteOutput(format, result, func() { printPrediction(result) }); err != nil {
		return err
	}

	if result.OverallRisk == prediction.RiskHigh || result.OverallRisk == prediction.RiskCritical {
		os.Exit(1)
	}
	return nil
}

func printPrediction(result *prediction.PredictionResult) {
	fmt.Printf("Deployment Risk: %s\n", result.OverallRisk)

	if len(result.Factors) == 0 {
		fmt.Println("\nNo risk factors identified.")
		return
	}

	fmt.Println("\nRisk Factors:")
	for _, f := range result.Factors {
		fmt.Printf("  [%s] %s - %s\n", f.Risk, f.Category, f.Description)
	}
}
