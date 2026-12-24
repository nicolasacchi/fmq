package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// run executes fmq with an empty home and returns what it printed.
func run(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	if os.Getenv("FMQ_TEST_HOME") == "" {
		t.Setenv("HOME", t.TempDir())
	}
	resetFlags(rootCmd) // cobra keeps the values of the previous run
	t.Cleanup(func() { resetFlags(rootCmd) })

	out, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	var errOut strings.Builder
	old := os.Stdout
	os.Stdout = out
	rootCmd.SetErr(&errOut)
	rootCmd.SetArgs(args)
	err = Execute()
	os.Stdout = old
	_ = out.Close()
	data, _ := os.ReadFile(out.Name())
	return string(data), errOut.String(), err
}

func resetFlags(cmd *cobra.Command) {
	reset := func(f *pflag.Flag) {
		if f.Changed {
			_ = f.Value.Set(f.DefValue)
			f.Changed = false
		}
	}
	cmd.Flags().VisitAll(reset)
	cmd.PersistentFlags().VisitAll(reset)
	for _, sub := range cmd.Commands() {
		resetFlags(sub)
	}
}

// vault writes files (name → frontmatter) into a directory called name.
func vault(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for file, fm := range files {
		if err := os.WriteFile(filepath.Join(dir, file), []byte("---\n"+fm+"\n---\n\ntext\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func paths(t *testing.T, args ...string) []string {
	t.Helper()
	out, _, err := run(t, append(args, "--format", "paths")...)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(out)
}

func TestQueryTheCurrentDirectory(t *testing.T) {
	for _, name := range []string{"notes", ".hidden"} {
		dir := vault(t, name, map[string]string{"a.md": "type: fix", "b.md": "type: guide"})
		t.Chdir(dir)
		for _, arg := range []string{".", "../" + name, dir} {
			if got := paths(t, "query", arg); !reflect.DeepEqual(got, []string{"a.md", "b.md"}) {
				t.Errorf("query %s in %s = %v", arg, name, got)
			}
		}
	}
}

func TestMissingVaultIsAnError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "typo")
	for _, args := range [][]string{{"query"}, {"stats"}, {"tags"}, {"types"}, {"values", "--field", "x"}, {"show"}} {
		if out, _, err := run(t, append(args, missing)...); err == nil || out != "" {
			t.Errorf("%v: out = %q, error = %v", args, out, err)
		}
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("FMQ_TEST_HOME", "keep")
	conf := filepath.Join(home, ".config", "fmq")
	if err := os.MkdirAll(conf, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, content := range []string{
		"default_vault = \"a\"\n[vaults.a]\npath = \"" + missing + "\"\n",
		"default_vault = \"a\"\n",
	} {
		if err := os.WriteFile(filepath.Join(conf, "config.toml"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := run(t, "query"); err == nil {
			t.Errorf("want an error with the config %q", content)
		}
	}
}

func TestBrokenFrontmatterIsNamed(t *testing.T) {
	dir := vault(t, "notes", map[string]string{"bad.md": "a: [1\nb: 2", "good.md": "type: fix"})
	out, stderr, err := run(t, "query", dir)
	if err != nil {
		t.Fatal(err)
	}
	var docs []map[string]any
	if err := json.Unmarshal([]byte(out), &docs); err != nil || len(docs) != 1 {
		t.Errorf("out = %s, %v", out, err)
	}
	if !strings.Contains(stderr, "skipped "+filepath.Join(dir, "bad.md")+": yaml:") || strings.Contains(stderr, "good.md") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestSort(t *testing.T) {
	dir := vault(t, "notes", map[string]string{
		"a.md": "n: 9\ndate: 2026-03-02",
		"b.md": "n: 10\ndate: \"2026-03-10\"",
		"c.md": "n: 1.5\ndate: 2026-02-28",
		"d.md": "title: neither",
	})
	for sort, want := range map[string]string{
		"n":         "c.md a.md b.md d.md",
		"n:desc":    "b.md a.md c.md d.md",
		"date":      "c.md a.md b.md d.md",
		"date:DESC": "b.md a.md c.md d.md",
	} {
		if got := strings.Join(paths(t, "query", dir, "--sort", sort), " "); got != want {
			t.Errorf("--sort %s = %s, want %s", sort, got, want)
		}
	}
	for _, args := range [][]string{{"--sort", "n:down"}, {"--format", "csv"}} {
		if _, _, err := run(t, append([]string{"query", dir}, args...)...); err == nil {
			t.Errorf("%v: want an error", args)
		}
	}
}

func TestFormatTableInAPipe(t *testing.T) {
	dir := vault(t, "notes", map[string]string{"a.md": "date: 2026-03-02"})
	out, _, err := run(t, "query", dir, "--format", "table")
	if err != nil || !strings.Contains(out, "PATH") || !strings.Contains(out, "2026-03-02 ") {
		t.Errorf("out = %s, %v", out, err)
	}
}

func TestValuesShowDatesAsWritten(t *testing.T) {
	dir := vault(t, "notes", map[string]string{"a.md": "date: 2026-03-02", "b.md": "date: 2026-03-02"})
	out, _, err := run(t, "values", dir, "--field", "date")
	if err != nil || !strings.Contains(out, `"2026-03-02": 2`) {
		t.Errorf("out = %s, %v", out, err)
	}
}

// show used to fall back to any file with the same name in a subdirectory.
func TestShowReadsOnlyTheNamedFile(t *testing.T) {
	dir := vault(t, "notes", map[string]string{"a.md": "type: fix"})
	sub := filepath.Join(dir, "sub")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "b.md"), []byte("---\ntype: other\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, _, err := run(t, "show", filepath.Join(dir, "a.md")); err != nil || !strings.Contains(out, "fix") {
		t.Errorf("out = %q, %v", out, err)
	}
	if out, _, err := run(t, "show", filepath.Join(dir, "b.md")); err == nil {
		t.Errorf("a missing file printed %q", out)
	}
}

func TestUnknownSubcommandIsAnError(t *testing.T) {
	if _, _, err := run(t, "config", "lst"); err == nil {
		t.Error("config lst: want an error, not a help page")
	}
}
