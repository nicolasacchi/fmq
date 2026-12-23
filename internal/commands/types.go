package commands

import (
	"fmt"

	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/nicolasacchi/fmq/internal/scanner"
	"github.com/spf13/cobra"
)

var typesCmd = &cobra.Command{
	Use:   "types [path]",
	Short: "List all document types with counts",
	Long: `List all unique values of the 'type' frontmatter field.

Examples:
  fmq types .
  fmq types . --json`,
	Args: cobra.MaximumNArgs(1),
	RunE: runTypes,
}

func runTypes(cmd *cobra.Command, args []string) error {
	path, err := resolvePath(args)
	if err != nil {
		return err
	}

	docs, err := scanner.Scan(path)
	if err != nil {
		return fmt.Errorf("scan: %w", err)
	}

	counts := make(map[string]int)
	for _, doc := range docs {
		v, ok := doc.Frontmatter["type"]
		if !ok || v == nil {
			counts["(no type)"]++
			continue
		}
		counts[fmt.Sprint(v)]++
	}

	return output.PrintCounts(counts, "TYPE", isJSON(), jqFlag)
}

func init() {
	rootCmd.AddCommand(typesCmd)
}
