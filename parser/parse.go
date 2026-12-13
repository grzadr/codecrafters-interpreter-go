package parser

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/codecrafters-io/interpreter-starter-go/scanner"
)

type expression interface {
	String() string
	Err() error
}

type literal struct {
	value scanner.ValueLiteral
}

func (e literal) String() string {
	return e.value.FmtValue()
}
func (e literal) Err() error { return nil }

type grouping struct {
	expr expression
	err  error
}

func (e grouping) String() string {
	return fmt.Sprintf("(group %s)", e.expr)
}

func (e grouping) Err() error { return e.err }

type unary struct {
	opr  scanner.Token
	expr expression
	err  error
}

func (e unary) String() string {
	return fmt.Sprintf("(%s %s)", e.opr.Raw(), e.expr)
}

func (e unary) Err() error { return e.err }

type binary struct {
	opr   scanner.Token
	left  expression
	right expression
	err   error
}

func (e binary) String() string {
	return fmt.Sprintf("(%s %s %s)", e.opr.Raw(), e.left, e.right)
}
func (e binary) Err() error { return nil }

type parser struct {
	tokens  []scanner.Token
	current int
}

func (p parser) peek() scanner.Token {
	return p.tokens[p.current]
}

func (p parser) previous() scanner.Token {
	return p.tokens[p.current-1]
}

func (p parser) isAtEnd() bool {
	return p.peek().Type() == scanner.EOF
}

func (p parser) isEndOfExpr() bool {
	return p.isAtEnd() || p.peek().Type() == scanner.SEMICOLON
}

func (p *parser) advance() scanner.Token {
	if !p.isAtEnd() {
		p.current++
	}

	return p.previous()
}

func (p parser) check(t scanner.TokenType) bool {
	return !p.isEndOfExpr() && p.peek().Type() == t
}

func (p *parser) match(types ...scanner.TokenType) bool {
	if slices.ContainsFunc(types, func(t scanner.TokenType) bool {
		return p.check(t)
	}) {
		p.advance()

		return true
	}

	return false
}

func (p *parser) consume(
	t scanner.TokenType,
	msg string,
) (scanner.Token, error) {
	if p.check(t) {
		return p.advance(), nil
	}

	return scanner.Token{}, fmt.Errorf(
		"[line %d] Error at '%s': %w",
			p.peek().,
			last.Raw(),
			t.Err(),
	)
}

func newParser(t *scanner.Tokenizer) (parser, error) {
	p := parser{
		tokens:  slices.Collect(t.Run()),
		current: 0,
	}

	var err error

	if t.Err() != nil {
		last := p.tokens[len(p.tokens)-1]

		err = fmt.Errorf(
			"[line %d] Error at '%s': %w",
			t.Line(),
			last.Raw(),
			t.Err(),
		)
	}

	return p, err
}

func newPrimaryExpression(p *parser) expression {
	if !p.match(
		scanner.FALSE,
		scanner.TRUE,
		scanner.NIL,
		scanner.NUMBER,
		scanner.STRING,
		scanner.LEFT_PAREN,
	) {
		panic(fmt.Sprintf("Unknown primary expression: %+v\n", p))
	}

	switch p.previous().Type() {
	case scanner.FALSE:
		return literal{
			value: scanner.BoolLiteral(false),
		}
	case scanner.TRUE:
		return literal{
			value: scanner.BoolLiteral(true),
		}
	case scanner.NIL:
		return literal{
			value: scanner.NullLiteral{},
		}
	case scanner.NUMBER, scanner.STRING:
		return literal{
			value: p.previous().Value(),
		}
	case scanner.LEFT_PAREN:
		expr := newExpression(p)
		p.consume(scanner.RIGHT_PAREN, "Expected ')'")

		return grouping{
			expr: expr,
		}
	}

	return nil
}

func newUnaryExpression(p *parser) expression {
	if p.match(scanner.BANG, scanner.MINUS) {
		return unary{
			opr:  p.previous(),
			expr: newUnaryExpression(p),
		}
	}

	return newPrimaryExpression(p)
}

func newFactorExpression(p *parser) expression {
	expr := newUnaryExpression(p)

	for p.match(scanner.SLASH, scanner.STAR) {
		expr = binary{
			opr:   p.previous(),
			left:  expr,
			right: newUnaryExpression(p),
		}
	}

	return expr
}

func newTermExpression(p *parser) expression {
	expr := newFactorExpression(p)

	for p.match(scanner.PLUS, scanner.MINUS) {
		expr = binary{
			opr:   p.previous(),
			left:  expr,
			right: newFactorExpression(p),
		}
	}

	return expr
}

func newComparisonExpression(p *parser) expression {
	expr := newTermExpression(p)

	for p.match(
		scanner.GREATER, scanner.GREATER_EQUAL,
		scanner.LESS, scanner.LESS_EQUAL) {
		expr = binary{
			opr:   p.previous(),
			left:  expr,
			right: newTermExpression(p),
		}
	}

	return expr
}

func newEqualityExpression(p *parser) expression {
	expr := newComparisonExpression(p)

	for p.match(scanner.BANG_EQUAL, scanner.EQUAL_EQUAL) {
		expr = binary{
			opr:   p.previous(),
			left:  expr,
			right: newComparisonExpression(p),
		}
	}

	return expr
}

func newExpression(p *parser) expression {
	if p.isAtEnd() {
		return nil
	}

	return newEqualityExpression(p)
}

const errCodeParsing = 65

func CmdParse(filename string) (code int, err error) {
	tokenizer, err := scanner.NewTokenizer(filename)
	if err != nil {
		return code, err
	}

	parser, err := newParser(&tokenizer)
	if err != nil {
		fmt.Fprintln(os.Stderr, "parser error")

		return errCodeParsing, err
	}

	fmt.Fprintf(os.Stderr, "%+v\n", parser)

	for {
		expr := newExpression(&parser)

		if expr == nil {
			break
		}

		if err := expr.Err(); err != nil {
			code = errCodeParsing

			fmt.Fprintf(os.Stderr, "[line %d] %s\n", tokenizer.Line(), err)

			break
		}

		fmt.Println(expr)
	}

	return code, err
}
