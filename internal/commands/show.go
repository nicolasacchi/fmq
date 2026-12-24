package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/nicolasacchi/fmq/internal/scanner"
	"github.com/nicolasacchi/fmq/internal/value"
	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show <file>",
	Short: "Show frontmatter of a single file",
	Long: `Display the YAML frontmatter of a single markdown file.

Examples:
  fmq show notes/example.md
  fmq show notes/example.md --json`,
	Args: cobra.ExactArgs(1),
	RunE: runShow,
}

func runShow(cmd *cobra.Command, args []string) error {
	path := args[0]

	frontmatter, err := scanner.ParseFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if frontmatter == nil {
		return fmt.Errorf("no frontmatter found in %s", path)
	}

	if isJSON() {
		return output.PrintJSON(frontmatter, jqFlag)
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.AppendHeader(table.Row{"FIELD", "VALUE"})

	for k, v := range frontmatter {
		t.AppendRow(table.Row{k, formatFieldValue(v)})
	}

	t.Render()
	return nil
}

func formatFieldValue(v any) string {
	switch val := v.(type) {
	case []any:
		parts := make([]string, len(val))
		for i, item := range val {
			parts[i] = value.String(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	default:
		return value.String(val)
	}
}

func init() {
	rootCmd.AddCommand(showCmd)
}
