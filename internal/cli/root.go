package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "agent-bench",
	Short: "A CLI tool to manage awesome-llm-agent-benchmarks",
	Long:  `A lightweight Go CLI to manage benchmark YAML data files.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
