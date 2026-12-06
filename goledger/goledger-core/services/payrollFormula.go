package services

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"

	"github.com/shopspring/decimal"
)

// A small, safe expression language for pay items ("base * 0.1", "min(base, 5000000) * 0.07",
// "if(years >= 5, 1000000, 0)"). It is evaluated with exact decimals, has no side effects, cannot call anything
// but the built-in functions, and limits the size and the nesting of the expression.

var (
	ErrFormulaSyntax   = errors.New("formula syntax error")
	ErrFormulaVariable = errors.New("the formula uses an unknown variable")
	ErrFormulaFunction = errors.New("the formula uses an unknown function")
	ErrFormulaDivZero  = errors.New("the formula divides by zero")
	ErrFormulaLimit    = errors.New("the formula is too long or too deeply nested")
)

const (
	maxFormulaLength = 500
	maxFormulaNest   = 40
)

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokNumber
	tokIdent
	tokOp
	tokLParen
	tokRParen
	tokComma
)

type token struct {
	kind tokenKind
	text string
}

func tokenize(src string) ([]token, error) {
	if len(src) > maxFormulaLength {
		return nil, ErrFormulaLimit
	}
	var out []token
	runes := []rune(src)
	for i := 0; i < len(runes); {
		r := runes[i]
		switch {
		case unicode.IsSpace(r):
			i++
		case r >= '0' && r <= '9' || r == '.':
			j := i
			dots := 0
			for j < len(runes) && (runes[j] >= '0' && runes[j] <= '9' || runes[j] == '.') {
				if runes[j] == '.' {
					dots++
				}
				j++
			}
			if dots > 1 {
				return nil, fmt.Errorf("%w: bad number %q", ErrFormulaSyntax, string(runes[i:j]))
			}
			out = append(out, token{tokNumber, string(runes[i:j])})
			i = j
		case r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			j := i
			for j < len(runes) && (runes[j] == '_' || (runes[j] >= 'a' && runes[j] <= 'z') || (runes[j] >= 'A' && runes[j] <= 'Z') || (runes[j] >= '0' && runes[j] <= '9')) {
				j++
			}
			out = append(out, token{tokIdent, strings.ToLower(string(runes[i:j]))})
			i = j
		case r == '(':
			out = append(out, token{tokLParen, "("})
			i++
		case r == ')':
			out = append(out, token{tokRParen, ")"})
			i++
		case r == ',':
			out = append(out, token{tokComma, ","})
			i++
		case strings.ContainsRune("+-*/", r):
			out = append(out, token{tokOp, string(r)})
			i++
		case strings.ContainsRune("<>=!", r):
			op := string(r)
			if i+1 < len(runes) && runes[i+1] == '=' {
				op += "="
				i++
			} else if r == '=' || r == '!' {
				return nil, fmt.Errorf("%w: use == and !=", ErrFormulaSyntax)
			}
			out = append(out, token{tokOp, op})
			i++
		default:
			return nil, fmt.Errorf("%w: unexpected character %q", ErrFormulaSyntax, string(r))
		}
	}
	return append(out, token{kind: tokEOF}), nil
}

type node struct {
	kind string // num | var | unary | binary | call
	num  decimal.Decimal
	name string // variable, function or operator
	args []*node
}

type parser struct {
	tokens []token
	pos    int
	depth  int
}

func (p *parser) peek() token { return p.tokens[p.pos] }
func (p *parser) next() token {
	t := p.tokens[p.pos]
	if t.kind != tokEOF {
		p.pos++
	}
	return t
}

// ParseFormula checks the syntax and returns the parsed expression.
func ParseFormula(src string) (*Formula2, error) {
	tokens, err := tokenize(src)
	if err != nil {
		return nil, err
	}
	if len(tokens) == 1 {
		return nil, fmt.Errorf("%w: the formula is empty", ErrFormulaSyntax)
	}
	p := &parser{tokens: tokens}
	root, err := p.parseComparison()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tokEOF {
		return nil, fmt.Errorf("%w: unexpected %q", ErrFormulaSyntax, p.peek().text)
	}
	return &Formula2{root: root}, nil
}

// Formula2 is a parsed pay-item expression (named to avoid clashing with the production Formula type).
type Formula2 struct{ root *node }

func (p *parser) parseComparison() (*node, error) {
	left, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}
	if t := p.peek(); t.kind == tokOp && (t.text == "<" || t.text == ">" || t.text == "<=" || t.text == ">=" || t.text == "==" || t.text == "!=") {
		p.next()
		right, err := p.parseAdditive()
		if err != nil {
			return nil, err
		}
		return &node{kind: "binary", name: t.text, args: []*node{left, right}}, nil
	}
	return left, nil
}

func (p *parser) parseAdditive() (*node, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOp && (p.peek().text == "+" || p.peek().text == "-") {
		op := p.next().text
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		left = &node{kind: "binary", name: op, args: []*node{left, right}}
	}
	return left, nil
}

func (p *parser) parseTerm() (*node, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOp && (p.peek().text == "*" || p.peek().text == "/") {
		op := p.next().text
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left = &node{kind: "binary", name: op, args: []*node{left, right}}
	}
	return left, nil
}

func (p *parser) parseUnary() (*node, error) {
	if t := p.peek(); t.kind == tokOp && (t.text == "-" || t.text == "+") {
		p.next()
		p.depth++
		if p.depth > maxFormulaNest {
			return nil, ErrFormulaLimit
		}
		inner, err := p.parseUnary()
		p.depth--
		if err != nil {
			return nil, err
		}
		if t.text == "+" {
			return inner, nil
		}
		return &node{kind: "unary", name: "-", args: []*node{inner}}, nil
	}
	return p.parsePrimary()
}

func (p *parser) parsePrimary() (*node, error) {
	t := p.next()
	switch t.kind {
	case tokNumber:
		n, err := decimal.NewFromString(t.text)
		if err != nil {
			return nil, fmt.Errorf("%w: bad number %q", ErrFormulaSyntax, t.text)
		}
		return &node{kind: "num", num: n}, nil
	case tokIdent:
		if p.peek().kind != tokLParen {
			return &node{kind: "var", name: t.text}, nil
		}
		p.next() // (
		p.depth++
		if p.depth > maxFormulaNest {
			return nil, ErrFormulaLimit
		}
		var args []*node
		if p.peek().kind != tokRParen {
			for {
				arg, err := p.parseComparison()
				if err != nil {
					return nil, err
				}
				args = append(args, arg)
				if p.peek().kind == tokComma {
					p.next()
					continue
				}
				break
			}
		}
		if p.next().kind != tokRParen {
			return nil, fmt.Errorf("%w: missing )", ErrFormulaSyntax)
		}
		p.depth--
		return &node{kind: "call", name: t.text, args: args}, nil
	case tokLParen:
		p.depth++
		if p.depth > maxFormulaNest {
			return nil, ErrFormulaLimit
		}
		inner, err := p.parseComparison()
		if err != nil {
			return nil, err
		}
		if p.next().kind != tokRParen {
			return nil, fmt.Errorf("%w: missing )", ErrFormulaSyntax)
		}
		p.depth--
		return inner, nil
	}
	return nil, fmt.Errorf("%w: unexpected %q", ErrFormulaSyntax, t.text)
}

var formulaFunctions = map[string]bool{"min": true, "max": true, "round": true, "floor": true, "ceil": true, "abs": true, "if": true}

func boolDecimal(b bool) decimal.Decimal {
	if b {
		return decimal.NewFromInt(1)
	}
	return decimal.Zero
}

func (n *node) eval(vars map[string]decimal.Decimal) (decimal.Decimal, error) {
	switch n.kind {
	case "num":
		return n.num, nil
	case "var":
		v, ok := vars[n.name]
		if !ok {
			return decimal.Zero, fmt.Errorf("%w: %s", ErrFormulaVariable, n.name)
		}
		return v, nil
	case "unary":
		v, err := n.args[0].eval(vars)
		return v.Neg(), err
	case "binary":
		a, err := n.args[0].eval(vars)
		if err != nil {
			return decimal.Zero, err
		}
		b, err := n.args[1].eval(vars)
		if err != nil {
			return decimal.Zero, err
		}
		switch n.name {
		case "+":
			return a.Add(b), nil
		case "-":
			return a.Sub(b), nil
		case "*":
			return a.Mul(b), nil
		case "/":
			if b.IsZero() {
				return decimal.Zero, ErrFormulaDivZero
			}
			return a.Div(b), nil
		case "<":
			return boolDecimal(a.LessThan(b)), nil
		case ">":
			return boolDecimal(a.GreaterThan(b)), nil
		case "<=":
			return boolDecimal(a.LessThanOrEqual(b)), nil
		case ">=":
			return boolDecimal(a.GreaterThanOrEqual(b)), nil
		case "==":
			return boolDecimal(a.Equal(b)), nil
		case "!=":
			return boolDecimal(!a.Equal(b)), nil
		}
	case "call":
		return n.evalCall(vars)
	}
	return decimal.Zero, ErrFormulaSyntax
}

func (n *node) evalCall(vars map[string]decimal.Decimal) (decimal.Decimal, error) {
	if !formulaFunctions[n.name] {
		return decimal.Zero, fmt.Errorf("%w: %s", ErrFormulaFunction, n.name)
	}
	if n.name == "if" { // lazy: only the chosen branch is evaluated
		if len(n.args) != 3 {
			return decimal.Zero, fmt.Errorf("%w: if needs 3 arguments", ErrFormulaSyntax)
		}
		cond, err := n.args[0].eval(vars)
		if err != nil {
			return decimal.Zero, err
		}
		if !cond.IsZero() {
			return n.args[1].eval(vars)
		}
		return n.args[2].eval(vars)
	}
	values := make([]decimal.Decimal, 0, len(n.args))
	for _, a := range n.args {
		v, err := a.eval(vars)
		if err != nil {
			return decimal.Zero, err
		}
		values = append(values, v)
	}
	switch n.name {
	case "min", "max":
		if len(values) < 2 {
			return decimal.Zero, fmt.Errorf("%w: %s needs at least 2 arguments", ErrFormulaSyntax, n.name)
		}
		out := values[0]
		for _, v := range values[1:] {
			if (n.name == "min" && v.LessThan(out)) || (n.name == "max" && v.GreaterThan(out)) {
				out = v
			}
		}
		return out, nil
	default: // round, floor, ceil, abs take one argument
		if len(values) != 1 {
			return decimal.Zero, fmt.Errorf("%w: %s needs 1 argument", ErrFormulaSyntax, n.name)
		}
		switch n.name {
		case "round":
			return values[0].Round(0), nil
		case "floor":
			return values[0].Floor(), nil
		case "ceil":
			return values[0].Ceil(), nil
		}
		return values[0].Abs(), nil
	}
}

// Eval evaluates the expression with the given variables (names are lower case).
func (f *Formula2) Eval(vars map[string]decimal.Decimal) (decimal.Decimal, error) {
	return f.root.eval(vars)
}

// Variables lists the variable names used by the expression (sorted, unique) so a formula can be validated
// against the names a payslip provides before it is saved.
func (f *Formula2) Variables() []string {
	seen := map[string]bool{}
	var walk func(n *node)
	walk = func(n *node) {
		if n.kind == "var" {
			seen[n.name] = true
		}
		for _, a := range n.args {
			walk(a)
		}
	}
	walk(f.root)
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// EvalFormula parses and evaluates in one step.
func EvalFormula(src string, vars map[string]decimal.Decimal) (decimal.Decimal, error) {
	f, err := ParseFormula(src)
	if err != nil {
		return decimal.Zero, err
	}
	return f.Eval(vars)
}
