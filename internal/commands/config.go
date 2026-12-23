package commands

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/nicolasacchi/fmq/internal/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage vault configurations",
}

var configAddCmd = &cobra.Command{
	Use:   "add <name> <path>",
	Short: "Add a named vault path",
	Long: `Add a named vault with its filesystem path.

Examples:
  fmq config add work /path/to/project/docs
  fmq config add personal ~/notes`,
	Args: cobra.ExactArgs(2),
	RunE: runConfigAdd,
}

var configListCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured vaults",
	RunE:  runConfigList,
}

var configDefaultCmd = &cobra.Command{
	Use:   "default <name>",
	Short: "Set the default vault",
	Args:  cobra.ExactArgs(1),
	RunE:  runConfigDefault,
}

func runConfigAdd(cmd *cobra.Command, args []string) error {
	name := args[0]
	vaultPath, err := filepath.Abs(args[1])
	if err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	cfg.Vaults[name] = config.Vault{Path: vaultPath}
	if cfg.DefaultVault == "" {
		cfg.DefaultVault = name
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Printf("Added vault %q → %s\n", name, vaultPath)
	if cfg.DefaultVault == name {
		fmt.Printf("Set as default vault\n")
	}
	return nil
}

func runConfigList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(cfg.Vaults) == 0 {
		fmt.Println("No vaults configured. Use 'fmq config add <name> <path>' to add one.")
		return nil
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.SetStyle(table.StyleLight)
	t.AppendHeader(table.Row{"NAME", "PATH", "DEFAULT"})

	for name, vault := range cfg.Vaults {
		def := ""
		if name == cfg.DefaultVault {
			def = "*"
		}
		t.AppendRow(table.Row{name, vault.Path, def})
	}

	t.Render()
	return nil
}

func runConfigDefault(cmd *cobra.Command, args []string) error {
	name := args[0]

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if _, ok := cfg.Vaults[name]; !ok {
		return fmt.Errorf("vault %q not found", name)
	}

	cfg.DefaultVault = name
	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Printf("Default vault set to %q\n", name)
	return nil
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configAddCmd)
	configCmd.AddCommand(configListCmd)
	configCmd.AddCommand(configDefaultCmd)
}
