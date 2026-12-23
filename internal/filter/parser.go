package filter

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Filter evaluates whether a frontmatter map matches a condition.
type Filter interface {
	Match(fm map[string]any) bool
}

// Parse parses a where-clause expression into a Filter tree.
func Parse(expr string) (Filter, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return &trueFilter{}, nil
	}
	p := &parser{input: expr, pos: 0}
	f, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	p.skipWhitespace()
	if p.pos < len(p.input) {
		return nil, fmt.Errorf("unexpected input at position %d: %q", p.pos, p.input[p.pos:])
	}
	return f, nil
}

type parser struct {
	input string
	pos   int
}

func (p *parser) parseOr() (Filter, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for {
		p.skipWhitespace()
		if p.matchKeyword("OR") {
			right, err := p.parseAnd()
			if err != nil {
				return nil, err
			}
			left = &orFilter{left: left, right: right}
		} else {
			break
		}
	}
	return left, nil
}

func (p *parser) parseAnd() (Filter, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		p.skipWhitespace()
		if p.matchKeyword("AND") {
			right, err := p.parsePrimary()
			if err != nil {
				return nil, err
			}
			left = &andFilter{left: left, right: right}
		} else {
			break
		}
	}
	return left, nil
}

func (p *parser) parsePrimary() (Filter, error) {
	p.skipWhitespace()

	// Parenthesized expression
	if p.pos < len(p.input) && p.input[p.pos] == '(' {
		p.pos++ // skip '('
		f, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		p.skipWhitespace()
		if p.pos >= len(p.input) || p.input[p.pos] != ')' {
			return nil, fmt.Errorf("expected ')' at position %d", p.pos)
		}
		p.pos++ // skip ')'
		return f, nil
	}

	// Field name
	field := p.readIdentifier()
	if field == "" {
		return nil, fmt.Errorf("expected field name at position %d", p.pos)
	}

	p.skipWhitespace()

	// Check for "exists" / "missing"
	if p.matchKeyword("exists") {
		return &existsFilter{field: field}, nil
	}
	if p.matchKeyword("missing") {
		return &missingFilter{field: field}, nil
	}

	// Check for "contains"
	if p.matchKeyword("contains") {
		p.skipWhitespace()
		value := p.readValue()
		return &containsFilter{field: field, value: value}, nil
	}

	// Comparison operator
	op := p.readOperator()
	if op == "" {
		return nil, fmt.Errorf("expected operator at position %d", p.pos)
	}

	p.skipWhitespace()
	value := p.readValue()

	return &compareFilter{field: field, op: op, value: value}, nil
}

func (p *parser) skipWhitespace() {
	for p.pos < len(p.input) && (p.input[p.pos] == ' ' || p.input[p.pos] == '\t') {
		p.pos++
	}
}

func (p *parser) matchKeyword(kw string) bool {
	if p.pos+len(kw) > len(p.input) {
		return false
	}
	candidate := p.input[p.pos : p.pos+len(kw)]
	if !strings.EqualFold(candidate, kw) {
		return false
	}
	// Ensure keyword is followed by space, ')', or end of input
	after := p.pos + len(kw)
	if after < len(p.input) && p.input[after] != ' ' && p.input[after] != '\t' && p.input[after] != ')' {
		return false
	}
	p.pos = after
	return true
}

var identRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_-]*`)

func (p *parser) readIdentifier() string {
	loc := identRe.FindStringIndex(p.input[p.pos:])
	if loc == nil {
		return ""
	}
	s := p.input[p.pos : p.pos+loc[1]]
	p.pos += loc[1]
	return s
}

func (p *parser) readOperator() string {
	p.skipWhitespace()
	for _, op := range []string{"!=", ">=", "<=", ">", "<", "="} {
		if strings.HasPrefix(p.input[p.pos:], op) {
			p.pos += len(op)
			return op
		}
	}
	return ""
}

func (p *parser) readValue() string {
	p.skipWhitespace()
	if p.pos >= len(p.input) {
		return ""
	}

	// Quoted value
	if p.input[p.pos] == '"' || p.input[p.pos] == '\'' {
		quote := p.input[p.pos]
		p.pos++
		start := p.pos
		for p.pos < len(p.input) && p.input[p.pos] != quote {
			p.pos++
		}
		val := p.input[start:p.pos]
		if p.pos < len(p.input) {
			p.pos++ // skip closing quote
		}
		return val
	}

	// Unquoted value — read until space, ')', or end
	start := p.pos
	for p.pos < len(p.input) && p.input[p.pos] != ' ' && p.input[p.pos] != '\t' && p.input[p.pos] != ')' {
		p.pos++
	}
	return p.input[start:p.pos]
}

// --- Filter implementations ---

type trueFilter struct{}

func (f *trueFilter) Match(fm map[string]any) bool { return true }

type andFilter struct {
	left, right Filter
}

func (f *andFilter) Match(fm map[string]any) bool {
	return f.left.Match(fm) && f.right.Match(fm)
}

type orFilter struct {
	left, right Filter
}

func (f *orFilter) Match(fm map[string]any) bool {
	return f.left.Match(fm) || f.right.Match(fm)
}

type existsFilter struct {
	field string
}

func (f *existsFilter) Match(fm map[string]any) bool {
	v, ok := fm[f.field]
	return ok && v != nil
}

type missingFilter struct {
	field string
}

func (f *missingFilter) Match(fm map[string]any) bool {
	v, ok := fm[f.field]
	return !ok || v == nil
}

type containsFilter struct {
	field string
	value string
}

func (f *containsFilter) Match(fm map[string]any) bool {
	v, ok := fm[f.field]
	if !ok {
		return false
	}

	switch arr := v.(type) {
	case []any:
		for _, item := range arr {
			if fmt.Sprint(item) == f.value {
				return true
			}
		}
	case []string:
		for _, item := range arr {
			if item == f.value {
				return true
			}
		}
	case string:
		return strings.Contains(arr, f.value)
	}
	return false
}

type compareFilter struct {
	field string
	op    string
	value string
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func (f *compareFilter) Match(fm map[string]any) bool {
	raw, ok := fm[f.field]
	if !ok || raw == nil {
		return false
	}

	fieldStr := fmt.Sprint(raw)

	// Date comparison
	if dateRe.MatchString(f.value) {
		ft, err1 := parseDate(fieldStr)
		vt, err2 := parseDate(f.value)
		if err1 == nil && err2 == nil {
			return compareDates(ft, vt, f.op)
		}
	}

	// String comparison
	return compareStrings(fieldStr, f.value, f.op)
}

func parseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func compareDates(a, b time.Time, op string) bool {
	switch op {
	case "=":
		return a.Equal(b)
	case "!=":
		return !a.Equal(b)
	case ">":
		return a.After(b)
	case ">=":
		return !a.Before(b)
	case "<":
		return a.Before(b)
	case "<=":
		return !a.After(b)
	}
	return false
}

func compareStrings(a, b, op string) bool {
	switch op {
	case "=":
		return strings.EqualFold(a, b)
	case "!=":
		return !strings.EqualFold(a, b)
	case ">":
		return a > b
	case ">=":
		return a >= b
	case "<":
		return a < b
	case "<=":
		return a <= b
	}
	return false
}
