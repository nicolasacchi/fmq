package scanner

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Document represents a markdown file with parsed YAML frontmatter.
type Document struct {
	Path        string         `json:"path"`
	Frontmatter map[string]any `json:"frontmatter"`
}

// Scan walks a directory recursively and returns all markdown files with
// frontmatter. Hidden directories and node_modules below root are left out; root
// itself can have any name, and can be a symbolic link. A root that cannot be read
// is an error. skipped is called for every file or directory that is left out
// because it cannot be read or parsed.
func Scan(root string, skipped func(path string, err error)) ([]Document, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() && !strings.HasSuffix(root, ".md") {
		return nil, fmt.Errorf("%s: not a directory or a markdown file", root)
	}
	var docs []Document

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == root {
				return err
			}
			skipped(path, err)
			return nil
		}

		if d.IsDir() {
			name := d.Name()
			if path != root && (strings.HasPrefix(name, ".") || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}

		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}

		fm, err := ParseFile(path)
		if err != nil {
			skipped(path, err)
			return nil
		}
		if fm == nil {
			return nil // no frontmatter
		}

		rel, _ := filepath.Rel(root, path)
		docs = append(docs, Document{
			Path:        rel,
			Frontmatter: fm,
		})
		return nil
	})

	return docs, err
}

// ParseFile returns the frontmatter of a file, nil when there is none.
func ParseFile(path string) (map[string]any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)

	// First line must be "---"
	if !scanner.Scan() || strings.TrimSpace(scanner.Text()) != "---" {
		// A first line longer than the buffer is not "---" either.
		if err := scanner.Err(); err != nil && !errors.Is(err, bufio.ErrTooLong) {
			return nil, err
		}
		return nil, nil
	}

	var sb strings.Builder
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "---" {
			break
		}
		sb.WriteString(line)
		sb.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("frontmatter: %w", err)
	}

	if sb.Len() == 0 {
		return nil, nil
	}

	var fm map[string]any
	if err := yaml.Unmarshal([]byte(sb.String()), &fm); err != nil {
		return nil, err
	}

	return fm, nil
}
