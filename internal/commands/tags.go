package commands

import (
	"fmt"

	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/nicolasacchi/fmq/internal/scanner"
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
		v, ok := doc.Frontmatter["tags"]
		if !ok {
			continue
		}
		if arr, ok := v.([]any); ok {
			for _, item := range arr {
				counts[fmt.Sprint(item)]++
			}
		}
	}

	return output.PrintCounts(counts, "TAG", isJSON(), jqFlag)
}

func init() {
	rootCmd.AddCommand(tagsCmd)
}
