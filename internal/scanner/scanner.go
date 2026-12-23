package scanner

import (
	"bufio"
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

// Scan walks a directory recursively and returns all markdown files with frontmatter.
func Scan(root string) ([]Document, error) {
	root = filepath.Clean(root)
	var docs []Document

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // skip inaccessible paths
		}

		if d.IsDir() {
			name := d.Name()
			if strings.HasPrefix(name, ".") || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}

		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}

		fm, err := parseFrontmatter(path)
		if err != nil || fm == nil {
			return nil // skip files without frontmatter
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

func parseFrontmatter(path string) (map[string]any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	// First line must be "---"
	if !scanner.Scan() || strings.TrimSpace(scanner.Text()) != "---" {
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

	if sb.Len() == 0 {
		return nil, nil
	}

	var fm map[string]any
	if err := yaml.Unmarshal([]byte(sb.String()), &fm); err != nil {
		return nil, err
	}

	return fm, nil
}
