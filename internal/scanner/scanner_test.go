package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScan(t *testing.T) {
	dir := t.TempDir()

	// File with frontmatter
	writeFile(t, filepath.Join(dir, "fix.md"), `---
type: fix
title: Test Fix
status: open
tags: [rails, caching]
---

# Fix: Test Fix

Content here.
`)

	// File without frontmatter
	writeFile(t, filepath.Join(dir, "plain.md"), `# Just a heading

No frontmatter here.
`)

	// File in subdirectory
	os.MkdirAll(filepath.Join(dir, "sub"), 0755)
	writeFile(t, filepath.Join(dir, "sub", "guide.md"), `---
type: guide
title: Sub Guide
updated: 2026-03-01
---

# Guide
`)

	// Hidden directory should be skipped
	os.MkdirAll(filepath.Join(dir, ".obsidian"), 0755)
	writeFile(t, filepath.Join(dir, ".obsidian", "config.md"), `---
type: config
---
`)

	docs, err := Scan(dir)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}

	if len(docs) != 2 {
		t.Fatalf("expected 2 docs, got %d", len(docs))
	}

	// Check first doc
	var fixDoc, guideDoc *Document
	for i := range docs {
		switch docs[i].Frontmatter["type"] {
		case "fix":
			fixDoc = &docs[i]
		case "guide":
			guideDoc = &docs[i]
		}
	}

	if fixDoc == nil {
		t.Fatal("fix.md not found")
	}
	if fixDoc.Frontmatter["title"] != "Test Fix" {
		t.Errorf("fix title = %v, want Test Fix", fixDoc.Frontmatter["title"])
	}
	tags, ok := fixDoc.Frontmatter["tags"].([]any)
	if !ok || len(tags) != 2 {
		t.Errorf("fix tags = %v, want [rails, caching]", fixDoc.Frontmatter["tags"])
	}

	if guideDoc == nil {
		t.Fatal("sub/guide.md not found")
	}
	if guideDoc.Path != filepath.Join("sub", "guide.md") {
		t.Errorf("guide path = %v, want sub/guide.md", guideDoc.Path)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
