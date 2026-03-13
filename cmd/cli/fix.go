package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"KubeSage/internal/ai"
	"KubeSage/internal/analyzer"
	"KubeSage/internal/dependencygraph"
	"KubeSage/internal/manifest"
)

func fixCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fix <file>",
		Short: "Auto-fix manifest issues using AI",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			output, _ := cmd.Flags().GetString("output")
			showDiff, _ := cmd.Flags().GetBool("diff")
			explain, _ := cmd.Flags().GetBool("explain")
			return runFix(args[0], output, showDiff, explain)
		},
	}
	cmd.Flags().String("output", "", "Write fixed YAML to file instead of stdout")
	cmd.Flags().Bool("diff", false, "Show diff between original and fixed")
	cmd.Flags().Bool("explain", false, "Print AI explanation of changes")
	return cmd
}

func runFix(path, output string, showDiff, explain bool) error {
	ctx := context.Background()

	parseResult, err := manifest.ParseFile(path)
	if err != nil {
		return fmt.Errorf("parsing %s: %w", path, err)
	}
	for _, parseErr := range parseResult.Errors {
		fmt.Fprintf(os.Stderr, "warning: %v\n", parseErr)
	}
	if len(parseResult.Manifests) == 0 {
		return fmt.Errorf("no manifests found in %s", path)
	}

	graph := dependencygraph.BuildGraph(parseResult.Manifests)
	engine := analyzer.NewDefaultAnalyzer(graph)
	issues := engine.Analyze(parseResult.Manifests)

	if len(issues) == 0 {
		fmt.Println("No issues found — manifest looks good.")
		return nil
	}

	fmt.Fprintf(os.Stderr, "Found %d issue(s). Calling AI to fix...\n\n", len(issues))

	// Read original file bytes for the prompt and diff.
	originalBytes, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	originalYAML := string(originalBytes)

	// Build AI client from environment.
	aiClient, err := ai.NewAIClient("", "", "")
	if err != nil {
		return fmt.Errorf("creating AI client: %w", err)
	}

	fixResult, err := ai.FixManifest(ctx, aiClient, ai.FixRequest{
		OriginalYAML: originalYAML,
		Issues:       issues,
	})
	if err != nil {
		return fmt.Errorf("AI fix failed: %w", err)
	}

	if output != "" {
		if err := os.WriteFile(output, []byte(fixResult.FixedYAML+"\n"), 0o644); err != nil {
			return fmt.Errorf("writing output file: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Fixed YAML written to %s\n", output)
	} else {
		fmt.Println(fixResult.FixedYAML)
	}

	if showDiff {
		fmt.Fprintln(os.Stderr, "\n--- original")
		fmt.Fprintln(os.Stderr, "+++ fixed")
		printSimpleDiff(originalYAML, fixResult.FixedYAML)
	}

	if explain && fixResult.Explanation != "" {
		fmt.Fprintln(os.Stderr, "\nExplanation:")
		fmt.Fprintln(os.Stderr, fixResult.Explanation)
	}

	return nil
}

// printSimpleDiff writes a set-based line diff to stderr (unordered; no context lines).
func printSimpleDiff(original, fixed string) {
	origLines := strings.Split(original, "\n")
	fixedLines := strings.Split(fixed, "\n")

	origSet := make(map[string]struct{}, len(origLines))
	for _, l := range origLines {
		origSet[l] = struct{}{}
	}
	fixedSet := make(map[string]struct{}, len(fixedLines))
	for _, l := range fixedLines {
		fixedSet[l] = struct{}{}
	}

	for _, l := range origLines {
		if _, ok := fixedSet[l]; !ok {
			fmt.Fprintf(os.Stderr, "- %s\n", l)
		}
	}
	for _, l := range fixedLines {
		if _, ok := origSet[l]; !ok {
			fmt.Fprintf(os.Stderr, "+ %s\n", l)
		}
	}
}
