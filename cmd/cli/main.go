package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)


func main() {
	root := &cobra.Command{
		Use:   "kubesage",
		Short: "AI-assisted Kubernetes reliability tool",
	}

	root.AddCommand(analyzeCmd())
	root.AddCommand(predictCmd())
	root.AddCommand(fixCmd())
	root.AddCommand(debugCmd())

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}



func debugCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "debug [pod|deployment] [name]",
		Short: "Debug runtime failures in the cluster",
		Args:  cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("[stub] debug: %v\n", args)
		},
	}
	cmd.Flags().String("namespace", "default", "Kubernetes namespace")
	cmd.Flags().String("kubeconfig", "", "Path to kubeconfig file")
	cmd.Flags().Bool("remediate", false, "Suggest and prompt for remediations")
	cmd.Flags().Bool("auto-remediate", false, "Automatically apply safe remediations")
	return cmd
}
