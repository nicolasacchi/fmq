package commands

import (
	"fmt"
	"strings"

	"github.com/nicolasacchi/clicore/cobrahelp"

	"github.com/spf13/cobra"

	"github.com/nicolasacchi/fmq/internal/config"
	"github.com/nicolasacchi/fmq/internal/output"
	"github.com/nicolasacchi/fmq/internal/scanner"
)

var (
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
	rootCmd.Version = v
}

// Execute runs fmq. An unknown subcommand of a group is an error, for which cobra
// alone prints a help page and reports success.
func Execute() error {
	return cobrahelp.Execute(rootCmd)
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
	if cfg.DefaultVault == "" {
		return ".", nil
	}
	p := cfg.DefaultPath()
	if p == "" {
		return "", fmt.Errorf("default vault %q has no path in %s", cfg.DefaultVault, config.ConfigPath())
	}
	return p, nil
}

// scanVault reads the vault named by the arguments or the config. Files that
// cannot be read are named on stderr: they would otherwise be missing without a
// word.
func scanVault(cmd *cobra.Command, args []string) ([]scanner.Document, error) {
	path, err := resolvePath(args)
	if err != nil {
		return nil, err
	}
	docs, err := scanner.Scan(path, func(path string, err error) {
		reason := strings.Join(strings.Fields(strings.ReplaceAll(err.Error(), path+": ", "")), " ")
		_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "skipped %s: %s\n", path, reason)
	})
	if err != nil {
		return nil, fmt.Errorf("scan: %w", err)
	}
	return docs, nil
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonFlag, "json", false, "Force JSON output")
	rootCmd.PersistentFlags().StringVar(&jqFlag, "jq", "", "gjson filter (applied to JSON output)")
}
