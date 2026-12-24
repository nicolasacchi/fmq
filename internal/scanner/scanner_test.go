package scanner

import (
	"os"
	"path/filepath"
	"strings"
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
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "sub", "guide.md"), `---
type: guide
title: Sub Guide
updated: 2026-03-01
---

# Guide
`)

	// Hidden directory should be skipped
	if err := os.MkdirAll(filepath.Join(dir, ".obsidian"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, ".obsidian", "config.md"), `---
type: config
---
`)

	docs, err := Scan(dir, func(path string, err error) { t.Errorf("skipped %s: %v", path, err) })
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

func TestScanFollowsASymlinkedRoot(t *testing.T) {
	dir := t.TempDir()
	vault, link := filepath.Join(dir, "vault"), filepath.Join(dir, "link")
	if err := os.Mkdir(vault, 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(vault, "a.md"), "---\ntype: fix\n---\n")
	if err := os.Symlink(vault, link); err != nil {
		t.Skip(err)
	}
	docs, err := Scan(link, func(string, error) {})
	if err != nil || len(docs) != 1 || docs[0].Path != "a.md" {
		t.Errorf("docs = %v, %v", docs, err)
	}
}

func TestScanReportsWhatItSkips(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "long.md"), "---\ntitle: "+strings.Repeat("x", 100_000)+"\ntype: fix\n---\n")
	writeFile(t, filepath.Join(dir, "minified.md"), strings.Repeat("x", 100_000))
	var skipped []string
	docs, err := Scan(dir, func(path string, _ error) { skipped = append(skipped, filepath.Base(path)) })
	if err != nil || len(docs) != 0 || len(skipped) != 1 || skipped[0] != "long.md" {
		t.Errorf("docs = %v, skipped = %v, %v", docs, skipped, err)
	}
}
