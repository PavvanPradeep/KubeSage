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
