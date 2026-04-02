package cli

import (
	"fmt"
	"os"
	"strings"

	"awesome-llm-agent-benchmarks/internal/storage"

	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Build the README.md file from YAML data",
	Long:  `Reads all benchmark YAML files in data/benchmarks and generates a Markdown table in README.md.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		benchmarks, err := storage.LoadAllBenchmarks()
		if err != nil {
			return fmt.Errorf("failed to load benchmarks: %w", err)
		}

		if len(benchmarks) == 0 {
			fmt.Println("No benchmarks found to build README.")
			return nil
		}

		var sb strings.Builder
		sb.WriteString("# awesome-llm-agent-benchmarks\n\n")
		sb.WriteString("A curated list of LLM Agent Benchmarks.\n\n")
		
		// Table Header
		sb.WriteString("| Name/Alias | Src | Task Domain/Sub-tasks | Evaluation Method | Metrics Reported | Test Set Size | Multi-Turn | Multi-Modal | Reproducibility |\n")
		sb.WriteString("| --- | --- | --- | --- | --- | --- | --- | --- | --- |\n")

		for _, b := range benchmarks {
			// Handle Name/Alias
			nameAlias := b.Name
			if b.Alias != "" {
				nameAlias = fmt.Sprintf("%s<br/>(%s)", b.Name, b.Alias)
			}

			// Handle Links
			srcLinks := ""
			for i, link := range b.Src {
				srcLinks += fmt.Sprintf("[Link %d](%s)<br/>", i+1, link)
			}
			if b.Paper != "" {
				srcLinks += fmt.Sprintf("[Paper](%s)<br/>", b.Paper)
			}

			// Task Domain
			domainStr := b.TaskDomain
			if b.SubTask != "" {
				domainStr += "<br/>*" + b.SubTask + "*"
			}

			// Boolean fields
			multiTurn := "No"
			if b.MultiTurn {
				multiTurn = "Yes"
			}
			
			multiModal := "No"
			if b.MultiModal {
				multiModal = "Yes"
			}

			// Clean up fields to not break Markdown table (replace newlines)
			evalMethod := strings.ReplaceAll(b.EvaluationMethod, "\n", " ")
			metrics := strings.ReplaceAll(b.MetricsReported, "\n", " ")
			repro := strings.ReplaceAll(b.Reproducibility, "\n", " ")

			row := fmt.Sprintf("| %s | %s | %s | %s | %s | %d | %s | %s | %s |\n",
				nameAlias,
				srcLinks,
				domainStr,
				evalMethod,
				metrics,
				b.TestSetSize,
				multiTurn,
				multiModal,
				repro,
			)
			sb.WriteString(row)
		}

		err = os.WriteFile("README.md", []byte(sb.String()), 0644)
		if err != nil {
			return fmt.Errorf("failed to write README.md: %w", err)
		}

		fmt.Printf("Successfully generated README.md with %d benchmarks.\n", len(benchmarks))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}
