package filter

import (
	"testing"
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
