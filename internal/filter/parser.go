package filter

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/nicolasacchi/fmq/internal/value"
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
			if value.String(item) == f.value {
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
	case time.Time:
		return strings.Contains(value.String(arr), f.value)
	}
	return false
}

type compareFilter struct {
	field string
	op    string
	value string
}

func (f *compareFilter) Match(fm map[string]any) bool {
	raw, ok := fm[f.field]
	if !ok || raw == nil {
		return false
	}
	if order, ok := value.CompareLiteral(raw, f.value); ok {
		return matchOrder(order, f.op)
	}

	// Text: equality ignores case, order does not.
	text := value.String(raw)
	switch f.op {
	case "=":
		return strings.EqualFold(text, f.value)
	case "!=":
		return !strings.EqualFold(text, f.value)
	}
	return matchOrder(strings.Compare(text, f.value), f.op)
}

func matchOrder(order int, op string) bool {
	switch op {
	case "=":
		return order == 0
	case "!=":
		return order != 0
	case ">":
		return order > 0
	case ">=":
		return order >= 0
	case "<":
		return order < 0
	case "<=":
		return order <= 0
	}
	return false
}
