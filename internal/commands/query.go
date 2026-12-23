package commands

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/nicolasacchi/fmq/internal/filter"
	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/nicolasacchi/fmq/internal/scanner"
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

Examples:
  fmq query . --where 'type=fix AND status=open'
  fmq query . --where 'tags contains caching' --sort date:desc
  fmq query . --where 'date >= 2026-03-01' --limit 10
  fmq query . --where 'severity=sev-2 OR severity=sev-1'
  fmq query . --where 'type=fix' --format paths`,
	Args: cobra.MaximumNArgs(1),
	RunE: runQuery,
}

func runQuery(cmd *cobra.Command, args []string) error {
	path, err := resolvePath(args)
	if err != nil {
		return err
	}

	docs, err := scanner.Scan(path)
	if err != nil {
		return fmt.Errorf("scan: %w", err)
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
		sortDocuments(matched, sortFlag)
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

	if isJSON() {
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
	fmt.Fprintf(cmd.ErrOrStderr(), "\n%d files matched\n", len(matched))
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

func sortDocuments(docs []scanner.Document, sortExpr string) {
	parts := strings.SplitN(sortExpr, ":", 2)
	field := parts[0]
	desc := len(parts) > 1 && parts[1] == "desc"

	sort.SliceStable(docs, func(i, j int) bool {
		a := fmt.Sprint(docs[i].Frontmatter[field])
		b := fmt.Sprint(docs[j].Frontmatter[field])

		// Try date comparison
		ta, ea := time.Parse("2006-01-02", a)
		tb, eb := time.Parse("2006-01-02", b)
		if ea == nil && eb == nil {
			if desc {
				return ta.After(tb)
			}
			return ta.Before(tb)
		}

		if desc {
			return a > b
		}
		return a < b
	})
}

func init() {
	rootCmd.AddCommand(queryCmd)
	queryCmd.Flags().StringVarP(&whereFlag, "where", "w", "", "Filter expression")
	queryCmd.Flags().StringVarP(&sortFlag, "sort", "s", "", "Sort field:direction (e.g. date:desc)")
	queryCmd.Flags().IntVarP(&limitFlag, "limit", "l", 0, "Maximum results")
	queryCmd.Flags().StringVarP(&formatFlag, "format", "f", "", "Output format: paths, table (default: auto)")
}
