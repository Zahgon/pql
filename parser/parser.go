// Copyright 2024 RunReveal Inc.
// SPDX-License-Identifier: Apache-2.0

// Package parser provides a parser and an Abstract Syntax Tree (AST) for the Pipeline Query Language.
package parser

type parser struct {
	source string
	tokens []Token
	pos    int

	splitKind TokenKind
}

// Parse converts a Pipeline Query Language query
// into an Abstract Syntax Tree (AST).
func Parse(query string) ([]Statement, error) { _ = "STUB: not implemented"; return nil, nil }

// Prevent returning a non-nil interface.

// Prevent returning a non-nil interface.

// We're okay with empty statements, we just ignore them.

// Next token, if present, guaranteed to be a semicolon.

func firstParse[T any](productions ...func() (T, error)) (T, error) {
	_ = "STUB: not implemented"
	return *new(T), nil
}

func (p *parser) letStatement() (*LetStatement, error) { _ = "STUB: not implemented"; return nil, nil }

func (p *parser) tabularExpr() (*TabularExpr, error) { _ = "STUB: not implemented"; return nil, nil }

func (p *parser) countOperator(pipe, keyword Token) (*CountOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parser) whereOperator(pipe, keyword Token) (*WhereOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parser) sortOperator(pipe, keyword Token) (*SortOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Check for a comma to see if we should proceed.

func (p *parser) sortTerm() (*SortTerm, error) { _ = "STUB: not implemented"; return nil, nil }

// asc/desc

// Good, but wait until next switch statement.

// nulls first/last

func (p *parser) takeOperator(pipe, keyword Token) (*TakeOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parser) topOperator(pipe, keyword Token) (*TopOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parser) rowCount() (Expr, error) { _ = "STUB: not implemented"; return *new(Expr), nil }

// Do basic check for common case of literals.

func (p *parser) projectOperator(pipe, keyword Token) (*ProjectOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parser) extendOperator(pipe, keyword Token) (*ExtendOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parser) renderOperator(pipe, keyword Token) (*RenderOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Parse chart type (required)

// Look for optional "with" clause

// Parse opening parenthesis

// Parse properties

// Check for comma or closing parenthesis

func (p *parser) renderProperty() (*RenderProperty, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Parse property name

// Parse equals sign

// Parse property value

func (p *parser) extendColumn() (*ExtendColumn, error) { _ = "STUB: not implemented"; return nil, nil }

func (p *parser) summarizeOperator(pipe, keyword Token) (*SummarizeOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (p *parser) summarizeColumn() (*SummarizeColumn, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var joinTypes = map[string]struct{}{
	"innerunique": {},
	"inner":       {},
	"leftouter":   {},
}

func (p *parser) joinOperator(pipe, keyword Token) (*JoinOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Optional "kind = JoinFlavor" clause.

// Right table:

// Conditions:

func (p *parser) asOperator(pipe, keyword Token) (*AsOperator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// exprList parses one or more comma-separated expressions.
func (p *parser) exprList() ([]Expr, error) { _ = "STUB: not implemented"; return nil, nil }

// If there's a notFoundError, we want to mask it from the caller.

func (p *parser) expr() (Expr, error) { _ = "STUB: not implemented"; return *new(Expr), nil }

// exprBinaryTrail parses zero or more (binaryOp, unaryExpr) sequences.
func (p *parser) exprBinaryTrail(x Expr, minPrecedence int) (Expr, error) {
	_ = "STUB: not implemented"
	return *new(Expr), nil
}

// Not a binary operator or below precedence threshold.

// Resolve any higher precedence operators first.

// Not a binary operator or below the precedence of the original operator.

func operatorPrecedence(op TokenKind) int { _ = "STUB: not implemented"; return 0 }

func (p *parser) unaryExpr() (Expr, error) { _ = "STUB: not implemented"; return *new(Expr), nil }

// already parsed a symbol

func (p *parser) primaryExpr() (Expr, error) { _ = "STUB: not implemented"; return *new(Expr), nil }

// innerPrimaryExpr parses the first element of a primary expression
// (i.e. a primary expression without any trailing index expressions).
func (p *parser) innerPrimaryExpr() (Expr, error) {
	_ = "STUB: not implemented"
	return *new(Expr), nil
}

// Look ahead for a dot-separated identifier.

// Dot-separated identifiers cannot be used as a function call.

// Plain identifier may be followed by an opening parenthesis for a function call.

// already consumed a parenthesis

func (p *parser) ident() (*Ident, error) { _ = "STUB: not implemented"; return nil, nil }

// qualifiedIdent parses one or more dot-separated identifiers.
func (p *parser) qualifiedIdent() (*QualifiedIdent, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// split advances the parser to right before the next token of the given kind,
// and returns a new parser that reads the tokens that were skipped over.
// It ignores tokens that are in parenthetical groups after the initial parse position.
// If no such token is found, split advances to EOF.
//
// For splitting by semicolon, see [*parser.splitSemi].
func (p *parser) split(search TokenKind) *parser {
	_ = "STUB: not implemented"
	// stack is the list of expected closing parentheses/brackets.
	// When a closing parenthesis/bracket is encountered,
	// the stack is popped to include the first matching parenthesis/bracket.
	return nil
}

// splitSemi advances the parser to right before the next semicolon,
// and returns a new parser that reads the tokens that were skipped over.
// If no semicolon is found, splitSemi advances to EOF.
func (p *parser) splitSemi() *parser { _ = "STUB: not implemented"; return nil }

func (p *parser) endSplit() error { _ = "STUB: not implemented"; return nil }

// This is a bug, but treating as an error instead of panicing.

func (p *parser) next() (Token, bool) { _ = "STUB: not implemented"; return *new(Token), false }

// Once we produce EOF, don't permit rewinding.

func (p *parser) prev() {
	_ = "STUB: not implemented"
	// Only allow rewinding to a previous token if it's in valid range,
	// and once we produce EOF, we will always produce EOF.
	return
}

func formatToken(source string, tok Token) string { _ = "STUB: not implemented"; return "" }

type parseError struct {
	source string
	span   Span
	err    error
}

func (e *parseError) Error() string { _ = "STUB: not implemented"; return "" }

func (e *parseError) Unwrap() error { _ = "STUB: not implemented"; return nil }

func linecol(source string, pos int) (line, col int) { _ = "STUB: not implemented"; return 0, 0 }

func joinErrors(args ...error) error { _ = "STUB: not implemented"; return nil }

// opaqueError is an error that does not unwrap its underlying error.
type opaqueError struct {
	error
}

func makeErrorOpaque(err error) error { _ = "STUB: not implemented"; return nil }

// notFoundError is a sentinel for a production that did not parse anything.
type notFoundError struct {
	err error
}

func isNotFound(err error) bool { _ = "STUB: not implemented"; return false }

func (e notFoundError) Error() string { _ = "STUB: not implemented"; return "" }

func (e notFoundError) Unwrap() error { _ = "STUB: not implemented"; return nil }

type multiUnwrapper interface {
	Unwrap() []error
}
