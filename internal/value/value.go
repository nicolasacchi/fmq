// Package value compares and prints frontmatter values. YAML gives them a type:
// an unquoted 2026-03-01 is a time.Time, an unquoted 10 an int.
package value

import (
	"cmp"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// String returns the text of a value as it is written in the frontmatter: a date
// is 2026-03-01, not Go's "2026-03-01 00:00:00 +0000 UTC".
func String(v any) string {
	switch val := v.(type) {
	case time.Time:
		if val.Equal(day(val)) && val.Location() == time.UTC {
			return val.Format("2006-01-02")
		}
		return val.Format(time.RFC3339Nano)
	case []any:
		parts := make([]string, len(val))
		for i, item := range val {
			parts[i] = String(item)
		}
		return "[" + strings.Join(parts, " ") + "]"
	default:
		return fmt.Sprint(v)
	}
}

// CompareLiteral compares a frontmatter value with a literal of a where clause:
// as dates when both are dates, as numbers when the value is a YAML number and the
// literal is one too, otherwise as text. A literal without a time stands for the
// whole day. ok is false for text, which the caller compares.
func CompareLiteral(v any, literal string) (order int, ok bool) {
	if lit, dateOnly, isTime := parseTime(literal); isTime {
		if t, _, isTime := asTime(v); isTime {
			if dateOnly {
				t = day(t)
			}
			return t.Compare(lit), true
		}
	}
	if isNumber(v) {
		if i, err := strconv.ParseInt(literal, 10, 64); err == nil {
			return compareNumbers(v, i), true
		}
		if f, err := strconv.ParseFloat(literal, 64); err == nil && !math.IsNaN(f) {
			return compareNumbers(v, f), true
		}
	}
	return 0, false
}

// Compare orders two values for sorting: numbers, then dates, then text.
func Compare(a, b any) int {
	ra, rb := rank(a), rank(b)
	if ra != rb {
		return cmp.Compare(ra, rb)
	}
	switch ra {
	case rankNumber:
		return compareNumbers(a, b)
	case rankTime:
		ta, _, _ := asTime(a)
		tb, _, _ := asTime(b)
		return ta.Compare(tb)
	}
	return strings.Compare(String(a), String(b))
}

const (
	rankNumber = iota
	rankTime
	rankText
)

func rank(v any) int {
	if isNumber(v) {
		return rankNumber
	}
	if _, _, ok := asTime(v); ok {
		return rankTime
	}
	return rankText
}

func isNumber(v any) bool {
	switch v.(type) {
	case int, int64, uint64, float64:
		return true
	}
	return false
}

// compareNumbers compares whole numbers exactly, the others as float64.
func compareNumbers(a, b any) int {
	ia, okA := asInt(a)
	ib, okB := asInt(b)
	if okA && okB {
		return cmp.Compare(ia, ib)
	}
	return cmp.Compare(asFloat(a), asFloat(b))
}

func asInt(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	}
	return 0, false
}

func asFloat(v any) float64 {
	switch n := v.(type) {
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case uint64:
		return float64(n)
	case float64:
		return n
	}
	return math.NaN()
}

// asTime returns the date in a value: a YAML date, or a quoted one.
func asTime(v any) (t time.Time, dateOnly, ok bool) {
	switch val := v.(type) {
	case time.Time:
		return val, false, true
	case string:
		return parseTime(val)
	}
	return time.Time{}, false, false
}

func parseTime(s string) (t time.Time, dateOnly, ok bool) {
	if t, err := time.Parse("2006-1-2", s); err == nil {
		return t, true, true
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02T15:04", "2006-01-02 15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, false, true
		}
	}
	return time.Time{}, false, false
}

// day returns midnight UTC of the calendar day that t shows in its own time zone.
func day(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
