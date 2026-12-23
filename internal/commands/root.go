package commands

import (
	"github.com/nicolasacchi/fmq/internal/config"
	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/spf13/cobra"
)

var (
	version  = "dev"
	jsonFlag bool
	jqFlag   string
)

var rootCmd = &cobra.Command{
	Use:           "fmq",
	Short:         "Frontmatter Query — query markdown files by YAML frontmatter",
	Long:          `fmq scans markdown files, parses YAML frontmatter, and lets you filter, sort, and query by field values. No database, no indexing — just fast filesystem scanning.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func SetVersion(v string) {
	version = v
	rootCmd.Version = v
}

func Execute() error {
	return rootCmd.Execute()
}

func isJSON() bool {
	return output.IsJSON(jsonFlag, jqFlag)
}

// resolvePath resolves the vault path from args or config.
func resolvePath(args []string) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	cfg, err := config.Load()
	if err != nil {
		return "", err
	}
	p := cfg.DefaultPath()
	if p == "" {
		return ".", nil
	}
	return p, nil
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonFlag, "json", false, "Force JSON output")
	rootCmd.PersistentFlags().StringVar(&jqFlag, "jq", "", "gjson filter (applied to JSON output)")
}
