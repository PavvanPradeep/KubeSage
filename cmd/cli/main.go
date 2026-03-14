package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"KubeSage/pkg/utils"
)

// globalCfg is loaded once before any subcommand runs and is available to all commands.
var globalCfg *utils.Config

func main() {
	root := &cobra.Command{
		Use:   "kubesage",
		Short: "AI-assisted Kubernetes reliability tool",
		// Load .kubesage.yaml config before every subcommand.
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := utils.LoadConfig()
			if err != nil {
				cfg = utils.DefaultConfig()
			}
			globalCfg = cfg
			return nil
		},
	}

	root.PersistentFlags().StringP("output-format", "o", "text", "Output format: text, json, yaml")

	root.AddCommand(analyzeCmd())
	root.AddCommand(predictCmd())
	root.AddCommand(fixCmd())
	root.AddCommand(debugCmd())
	root.AddCommand(watchCmd())

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
