package filter

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestParseAndMatch(t *testing.T) {
	fm := map[string]any{
		"type":     "fix",
		"status":   "open",
		"severity": "high",
		"date":     "2026-03-15",
		"tags":     []any{"rails", "caching", "performance"},
		"incident": "INC-001",
	}

	tests := []struct {
		expr   string
		expect bool
	}{
		// Simple equality
		{"type=fix", true},
		{"type=incident", false},
		{"status=open", true},

		// Not equal
		{"type!=incident", true},
		{"type!=fix", false},

		// AND
		{"type=fix AND status=open", true},
		{"type=fix AND status=closed", false},

		// OR
		{"type=fix OR type=incident", true},
		{"type=guide OR type=incident", false},

		// Contains
		{"tags contains caching", true},
		{"tags contains stripe", false},
		{"tags contains rails", true},

		// Exists / Missing
		{"incident exists", true},
		{"commander missing", true},
		{"type exists", true},

		// Date comparisons
		{"date >= 2026-03-01", true},
		{"date >= 2026-04-01", false},
		{"date < 2026-04-01", true},
		{"date = 2026-03-15", true},

		// Grouped
		{"(type=fix OR type=incident) AND status=open", true},
		{"(type=guide OR type=incident) AND status=open", false},

		// Empty expression matches all
		{"", true},
	}

	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			f, err := Parse(tt.expr)
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.expr, err)
			}
			got := f.Match(fm)
			if got != tt.expect {
				t.Errorf("Parse(%q).Match() = %v, want %v", tt.expr, got, tt.expect)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []string{
		"AND type=fix",
		"((type=fix)",
		"type=fix))",
	}

	for _, expr := range tests {
		t.Run(expr, func(t *testing.T) {
			_, err := Parse(expr)
			if err == nil {
				t.Errorf("Parse(%q) expected error, got nil", expr)
			}
		})
	}
}

// Values as yaml.v3 decodes them.
func TestTypedValues(t *testing.T) {
	var fm map[string]any
	if err := yaml.Unmarshal([]byte(`
date: 2026-03-01
at: 2026-03-01T10:30:00Z
quoted: "2026-03-01"
n: 10
price: 9.5
version: 1.10
id: 9007199254740993
text: "10"
days: [2026-03-01, 2026-03-02]
`), &fm); err != nil {
		t.Fatal(err)
	}
	for expr, want := range map[string]bool{
		"date = 2026-03-01":        true,
		"date != 2026-03-01":       false,
		"date <= 2026-03-01":       true,
		"date >= 2026-03-01":       true,
		"date < 2026-03-01":        false,
		"date > 2026-02-28":        true,
		"date contains 2026-03":    true,
		"date >= 2026-03":          true,
		"days contains 2026-03-02": true,
		"quoted = 2026-03-01":      true,

		// A date without a time is the whole day.
		"at = 2026-03-01":           true,
		"at <= 2026-03-01":          true,
		"at > 2026-03-01":           false,
		"at > 2026-03-01T10:00:00Z": true,
		"at < '2026-03-01 11:00'":   true,

		"n > 9":        true,
		"n < 9":        false,
		"n = 10":       true,
		"n = 10.0":     true,
		"n != 10":      false,
		"n >= 9.5":     true,
		"price < 10":   true,
		"version=1.10": true,

		"id = 9007199254740992": false,
		"n = ten":               false,
		"text > 9":              false, // quoted: text
		"text = 10":             true,
	} {
		f, err := Parse(expr)
		if err != nil {
			t.Fatalf("Parse(%q): %v", expr, err)
		}
		if got := f.Match(fm); got != want {
			t.Errorf("%s = %v, want %v", expr, got, want)
		}
	}
}
