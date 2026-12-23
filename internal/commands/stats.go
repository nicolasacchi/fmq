package commands

import (
	"fmt"
	"sort"
	"strings"

	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/nicolasacchi/fmq/internal/scanner"
	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats [path]",
	Short: "Summary statistics of vault frontmatter",
	Long: `Show summary statistics: file count, types, statuses, tags.

Examples:
  fmq stats .
  fmq stats . --json`,
	Args: cobra.MaximumNArgs(1),
	RunE: runStats,
}

type statsResult struct {
	Files    int            `json:"files"`
	Types    map[string]int `json:"types"`
	Statuses map[string]int `json:"statuses"`
	Tags     map[string]int `json:"tags"`
}

func runStats(cmd *cobra.Command, args []string) error {
	path, err := resolvePath(args)
	if err != nil {
		return err
	}

	docs, err := scanner.Scan(path)
	if err != nil {
		return fmt.Errorf("scan: %w", err)
	}

	result := statsResult{
		Files:    len(docs),
		Types:    make(map[string]int),
		Statuses: make(map[string]int),
		Tags:     make(map[string]int),
	}

	for _, doc := range docs {
		if v, ok := doc.Frontmatter["type"]; ok && v != nil {
			result.Types[fmt.Sprint(v)]++
		}
		if v, ok := doc.Frontmatter["status"]; ok && v != nil {
			result.Statuses[fmt.Sprint(v)]++
		}
		if v, ok := doc.Frontmatter["tags"]; ok {
			if arr, ok := v.([]any); ok {
				for _, item := range arr {
					result.Tags[fmt.Sprint(item)]++
				}
			}
		}
	}

	if isJSON() {
		return output.PrintJSON(result, jqFlag)
	}

	fmt.Printf("Files: %d\n\n", result.Files)

	fmt.Println("Types:")
	printSorted(result.Types)

	fmt.Println("\nStatuses:")
	printSorted(result.Statuses)

	fmt.Println("\nTags:")
	printSorted(result.Tags)

	return nil
}

func printSorted(m map[string]int) {
	type entry struct {
		Name  string
		Count int
	}
	var entries []entry
	for k, v := range m {
		entries = append(entries, entry{k, v})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Count > entries[j].Count
	})

	parts := make([]string, len(entries))
	for i, e := range entries {
		parts[i] = fmt.Sprintf("  %s (%d)", e.Name, e.Count)
	}
	fmt.Println(strings.Join(parts, "\n"))
}

func init() {
	rootCmd.AddCommand(statsCmd)
}
