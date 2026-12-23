package commands

import (
	"fmt"

	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/nicolasacchi/fmq/internal/scanner"
	"github.com/spf13/cobra"
)

var fieldFlag string

var valuesCmd = &cobra.Command{
	Use:   "values [path]",
	Short: "List unique values for a frontmatter field",
	Long: `List all unique values for a specific frontmatter field with counts.

Examples:
  fmq values . --field status
  fmq values . --field type
  fmq values . --field severity --json`,
	Args: cobra.MaximumNArgs(1),
	RunE: runValues,
}

func runValues(cmd *cobra.Command, args []string) error {
	if fieldFlag == "" {
		return fmt.Errorf("--field is required")
	}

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
		v, ok := doc.Frontmatter[fieldFlag]
		if !ok || v == nil {
			continue
		}

		switch val := v.(type) {
		case []any:
			for _, item := range val {
				counts[fmt.Sprint(item)]++
			}
		default:
			counts[fmt.Sprint(val)]++
		}
	}

	return output.PrintCounts(counts, fieldFlag, isJSON(), jqFlag)
}

func init() {
	rootCmd.AddCommand(valuesCmd)
	valuesCmd.Flags().StringVar(&fieldFlag, "field", "", "Field name to inspect")
	valuesCmd.MarkFlagRequired("field")
}
