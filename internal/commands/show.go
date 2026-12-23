package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/nicolasacchi/fmq/internal/scanner"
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

	docs, err := scanner.Scan(path)
	if err != nil {
		// If path is a file (not directory), scan parent and filter
		docs, err = scanSingleFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
	}

	if len(docs) == 0 {
		return fmt.Errorf("no frontmatter found in %s", path)
	}

	doc := docs[0]

	if isJSON() {
		return output.PrintJSON(doc.Frontmatter, jqFlag)
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.AppendHeader(table.Row{"FIELD", "VALUE"})

	for k, v := range doc.Frontmatter {
		t.AppendRow(table.Row{k, formatFieldValue(v)})
	}

	t.Render()
	return nil
}

func scanSingleFile(path string) ([]scanner.Document, error) {
	// For a single file, scan the directory containing it and filter by filename
	dir := path
	base := ""
	if idx := strings.LastIndex(path, "/"); idx >= 0 {
		dir = path[:idx]
		base = path[idx+1:]
	}
	if dir == "" {
		dir = "."
	}

	docs, err := scanner.Scan(dir)
	if err != nil {
		return nil, err
	}

	if base != "" {
		var filtered []scanner.Document
		for _, doc := range docs {
			if doc.Path == base || strings.HasSuffix(doc.Path, "/"+base) {
				filtered = append(filtered, doc)
			}
		}
		return filtered, nil
	}
	return docs, nil
}

func formatFieldValue(v any) string {
	switch val := v.(type) {
	case []any:
		parts := make([]string, len(val))
		for i, item := range val {
			parts[i] = fmt.Sprint(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	default:
		return fmt.Sprint(val)
	}
}

func init() {
	rootCmd.AddCommand(showCmd)
}
