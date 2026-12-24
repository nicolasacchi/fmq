package output

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/nicolasacchi/fmq/internal/value"
	"github.com/tidwall/gjson"
	"golang.org/x/term"
)

// IsJSON returns true if output should be JSON (non-TTY, --json flag, or --jq set).
func IsJSON(jsonFlag bool, jqFilter string) bool {
	if jsonFlag || jqFilter != "" {
		return true
	}
	return !term.IsTerminal(int(os.Stdout.Fd()))
}

// PrintJSON prints data as indented JSON, applying optional gjson filter.
func PrintJSON(data any, jqFilter string) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}

	if jqFilter != "" {
		result := gjson.GetBytes(b, jqFilter)
		if !result.Exists() {
			fmt.Println("null")
			return nil
		}
		if result.IsArray() || result.IsObject() {
			var parsed any
			if err := json.Unmarshal([]byte(result.Raw), &parsed); err != nil {
				return err
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(parsed)
		}
		fmt.Println(result.String())
		return nil
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

// PrintPaths prints one file path per line.
func PrintPaths(paths []string) {
	for _, p := range paths {
		fmt.Println(p)
	}
}

// DocumentRow represents a document for table display.
type DocumentRow struct {
	Path   string
	Fields map[string]any
}

// PrintTable prints documents as a formatted table.
func PrintTable(rows []DocumentRow, columns []string) {
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)

	header := table.Row{"PATH"}
	for _, col := range columns {
		header = append(header, strings.ToUpper(col))
	}
	t.AppendHeader(header)

	for _, row := range rows {
		r := table.Row{row.Path}
		for _, col := range columns {
			v := row.Fields[col]
			if v == nil {
				r = append(r, "")
			} else {
				r = append(r, formatValue(v))
			}
		}
		t.AppendRow(r)
	}

	t.Render()
}

// PrintCounts prints a name/count table.
func PrintCounts(counts map[string]int, header string, jsonMode bool, jqFilter string) error {
	if jsonMode {
		return PrintJSON(counts, jqFilter)
	}

	type entry struct {
		Name  string
		Count int
	}
	var entries []entry
	for k, v := range counts {
		entries = append(entries, entry{k, v})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Count > entries[j].Count
	})

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.AppendHeader(table.Row{header, "COUNT"})

	for _, e := range entries {
		t.AppendRow(table.Row{e.Name, e.Count})
	}

	t.Render()
	return nil
}

func formatValue(v any) string {
	switch val := v.(type) {
	case []any:
		parts := make([]string, len(val))
		for i, item := range val {
			parts[i] = value.String(item)
		}
		return strings.Join(parts, ", ")
	default:
		return value.String(val)
	}
}
