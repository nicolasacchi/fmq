package commands

import (
	"fmt"
	"sort"
	"strings"

	"github.com/nicolasacchi/fmq/internal/filter"
	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/nicolasacchi/fmq/internal/scanner"
	"github.com/nicolasacchi/fmq/internal/value"
	"github.com/spf13/cobra"
)

var (
	whereFlag  string
	sortFlag   string
	limitFlag  int
	formatFlag string
)

var queryCmd = &cobra.Command{
	Use:   "query [path]",
	Short: "Query files by frontmatter fields",
	Long: `Query markdown files by frontmatter fields using a where clause.

Operators: = != > >= < <= contains exists missing, joined with AND, OR and ( ).
Dates and numbers are compared as such, not as text; a date without a time stands
for the whole day. A value that is quoted in the frontmatter is text, unless it
is a date. A path that does not exist is an error; files that cannot be parsed are
named on stderr.

Examples:
  fmq query . --where 'type=fix AND status=open'
  fmq query . --where 'tags contains caching' --sort date:desc
  fmq query . --where 'date >= 2026-03-01' --limit 10
  fmq query . --where 'priority > 9'
  fmq query . --where 'severity=sev-2 OR severity=sev-1'
  fmq query . --where 'type=fix' --format paths`,
	Args: cobra.MaximumNArgs(1),
	RunE: runQuery,
}

func runQuery(cmd *cobra.Command, args []string) error {
	sortField, sortDesc, err := parseSort(sortFlag)
	if err != nil {
		return err
	}
	switch formatFlag {
	case "", "paths", "table":
	default:
		return fmt.Errorf("invalid --format %q: use paths or table (JSON: --json)", formatFlag)
	}

	docs, err := scanVault(cmd, args)
	if err != nil {
		return err
	}

	// Filter
	f, err := filter.Parse(whereFlag)
	if err != nil {
		return fmt.Errorf("parse filter: %w", err)
	}

	var matched []scanner.Document
	for _, doc := range docs {
		if f.Match(doc.Frontmatter) {
			matched = append(matched, doc)
		}
	}

	// Sort
	if sortFlag != "" {
		sortDocuments(matched, sortField, sortDesc)
	}

	// Limit
	if limitFlag > 0 && len(matched) > limitFlag {
		matched = matched[:limitFlag]
	}

	// Output
	if formatFlag == "paths" {
		paths := make([]string, len(matched))
		for i, doc := range matched {
			paths[i] = doc.Path
		}
		output.PrintPaths(paths)
		return nil
	}

	// --format table also works in a pipe, unless JSON is asked for by name.
	forceTable := formatFlag == "table" && !jsonFlag && jqFlag == ""
	if isJSON() && !forceTable {
		return output.PrintJSON(matched, jqFlag)
	}

	// Table output — auto-detect columns from frontmatter keys
	columns := detectColumns(matched)
	rows := make([]output.DocumentRow, len(matched))
	for i, doc := range matched {
		rows[i] = output.DocumentRow{
			Path:   doc.Path,
			Fields: doc.Frontmatter,
		}
	}

	output.PrintTable(rows, columns)
	_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "\n%d files matched\n", len(matched))
	return nil
}

func detectColumns(docs []scanner.Document) []string {
	// Priority columns — show these first if they exist
	priority := []string{"type", "title", "status", "severity", "date", "updated"}
	seen := make(map[string]int)

	for _, doc := range docs {
		for k := range doc.Frontmatter {
			seen[k]++
		}
	}

	var columns []string
	for _, col := range priority {
		if seen[col] > 0 {
			columns = append(columns, col)
			delete(seen, col)
		}
	}

	// Add remaining columns sorted alphabetically
	var remaining []string
	for k := range seen {
		remaining = append(remaining, k)
	}
	sort.Strings(remaining)
	columns = append(columns, remaining...)

	return columns
}

// parseSort splits field:direction. The direction is asc (default) or desc.
func parseSort(expr string) (field string, desc bool, err error) {
	field, dir, _ := strings.Cut(expr, ":")
	switch strings.ToLower(dir) {
	case "", "asc":
		return field, false, nil
	case "desc":
		return field, true, nil
	}
	return "", false, fmt.Errorf("invalid --sort direction %q: use asc or desc", dir)
}

// sortDocuments sorts by a field. Documents without it come last in both
// directions.
func sortDocuments(docs []scanner.Document, field string, desc bool) {
	sort.SliceStable(docs, func(i, j int) bool {
		a, b := docs[i].Frontmatter[field], docs[j].Frontmatter[field]
		if a == nil || b == nil {
			return a != nil && b == nil
		}
		if desc {
			return value.Compare(a, b) > 0
		}
		return value.Compare(a, b) < 0
	})
}

func init() {
	rootCmd.AddCommand(queryCmd)
	queryCmd.Flags().StringVarP(&whereFlag, "where", "w", "", "Filter expression")
	queryCmd.Flags().StringVarP(&sortFlag, "sort", "s", "", "Sort field:direction (e.g. date:desc)")
	queryCmd.Flags().IntVarP(&limitFlag, "limit", "l", 0, "Maximum results")
	queryCmd.Flags().StringVarP(&formatFlag, "format", "f", "", "Output format: paths, table (default: auto)")
}
