package commands

import (
	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/nicolasacchi/fmq/internal/value"
	"github.com/spf13/cobra"
)

var tagsCmd = &cobra.Command{
	Use:   "tags [path]",
	Short: "List all tags with file counts",
	Long: `List all tags found in frontmatter across all markdown files.

Examples:
  fmq tags .
  fmq tags . --json`,
	Args: cobra.MaximumNArgs(1),
	RunE: runTags,
}

func runTags(cmd *cobra.Command, args []string) error {
	docs, err := scanVault(cmd, args)
	if err != nil {
		return err
	}

	counts := make(map[string]int)
	for _, doc := range docs {
		v, ok := doc.Frontmatter["tags"]
		if !ok {
			continue
		}
		if arr, ok := v.([]any); ok {
			for _, item := range arr {
				counts[value.String(item)]++
			}
		}
	}

	return output.PrintCounts(counts, "TAG", isJSON(), jqFlag)
}

func init() {
	rootCmd.AddCommand(tagsCmd)
}
