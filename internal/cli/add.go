package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"awesome-llm-agent-benchmarks/internal/model"
	"awesome-llm-agent-benchmarks/internal/storage"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	dataFile string
	jsonData string
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new benchmark",
	Long:  `Add a new benchmark either via a file (--file) or via JSON string (--json).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		var b model.Benchmark

		if dataFile != "" {
			content, err := os.ReadFile(dataFile)
			if err != nil {
				return fmt.Errorf("failed to read file: %w", err)
			}
			// Let's support both json and yaml input
			// First try to unmarshal as slice (like TEMPLATE.yaml)
			var slice []model.Benchmark
			if err := yaml.Unmarshal(content, &slice); err == nil && len(slice) > 0 {
				b = slice[0]
			} else {
				// Try as a single object
				if err := yaml.Unmarshal(content, &b); err != nil {
					return fmt.Errorf("failed to parse file: %w", err)
				}
			}
		} else if jsonData != "" {
			if err := json.Unmarshal([]byte(jsonData), &b); err != nil {
				return fmt.Errorf("failed to parse json: %w", err)
			}
		} else {
			return fmt.Errorf("must provide either --file or --json flag")
		}

		if err := storage.SaveBenchmark(b); err != nil {
			return fmt.Errorf("failed to save benchmark: %w", err)
		}

		slug := storage.Slugify(b.Name)
		fmt.Printf("Successfully added benchmark '%s' to data/benchmarks/%s.yaml\n", b.Name, slug)
		return nil
	},
}

func init() {
	addCmd.Flags().StringVarP(&dataFile, "file", "f", "", "Path to a JSON or YAML file containing the benchmark data")
	addCmd.Flags().StringVarP(&jsonData, "json", "j", "", "JSON string containing the benchmark data")
	rootCmd.AddCommand(addCmd)
}
