// Copyright 2024 RunReveal Inc.
// SPDX-License-Identifier: Apache-2.0

// Package pql provides a Pipeline Query Language that can be translated into SQL.
package pql

import (
	"strings"
	"sync"

	"github.com/runreveal/pql/parser"
)

// Compile converts the given Pipeline Query Language statement
// into the equivalent SQL.
// This is equivalent to new(CompileOptions).Compile(source).
func Compile(source string) (string, error) { _ = "STUB: not implemented"; return "", nil }

// CompileOptions a set of optional parameters
// that configure compilation.
// nil is treated the same as the zero value.
type CompileOptions struct {
	// Parameters is a map of identifiers to SQL snippets to substitute in.
	// For example, a "foo": "$1" entry would replace unquoted "foo" identifiers
	// with "$1" in the resulting SQL.
	Parameters map[string]string
}

// Compile converts the given Pipeline Query Language statement
// into the equivalent SQL.
func (opts *CompileOptions) Compile(source string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// Skip let statements after the query:
// they should not be in scope.

type subquery struct {
	name      string
	sourceSQL string

	op   parser.TabularOperator
	sort *parser.SortOperator
	take *parser.TakeOperator
}

// splitQueries appends queries to dst that represent the given tabular expression.
// The last element of the returned slice will be the query that represents the full expression.
func splitQueries(dst []*subquery, source string, expr *parser.TabularExpr) ([]*subquery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// AsOperator gets treated basically the same as nil,
// but won't permit anything to be attached.

// Ensure that we add at least one subquery.

// chainSubquery returns a new subquery
// that either reads from the previous subquery
// or from the data source if there is no previous subquery.
func chainSubquery(dst []*subquery, dstStart int, src parser.TabularDataSource) (*subquery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func subqueryName(i int) string { _ = "STUB: not implemented"; return "" }

// canAttachSort reports whether the given operator's subquery can have a sort clause attached.
// This becomes significant for operators like "project"
// because they change the identifiers in scope.
func canAttachSort(op parser.TabularOperator) bool { _ = "STUB: not implemented"; return false }

const (
	leftJoinTableAlias  = "$left"
	rightJoinTableAlias = "$right"
)

func buildJoinCondition(conds []parser.Expr) parser.Expr {
	_ = "STUB: not implemented"
	return *new(parser.Expr)
}

func rewriteSimpleJoinCondition(c parser.Expr) parser.Expr {
	_ = "STUB: not implemented"
	return *new(parser.Expr)
}

func hasJoinTerms(x parser.Expr) (left, right bool) { _ = "STUB: not implemented"; return false, false }

func (sub *subquery) write(ctx *exprContext, sb *strings.Builder) error {
	_ = "STUB: not implemented"
	return nil
}

// TODO(maybe): Verify that these are aggregation function calls?

// First, write the source data

// Then add our render-specific metadata columns

// Add render properties with standardized prefixes

// Quote all values as strings since they're instructions for the renderer

// Use the literal value directly

// Use the identifier name

func dataSourceSQL(sb *strings.Builder, src parser.TabularDataSource) error {
	_ = "STUB: not implemented"
	return nil
}

func quoteIdentifier(sb *strings.Builder, name string) { _ = "STUB: not implemented"; return }

var builtinIdentifiers = map[string]string{
	"true":  "TRUE",
	"false": "FALSE",
	"null":  "NULL",
}

var binaryOps = map[parser.TokenKind]string{
	parser.TokenAnd:   "AND",
	parser.TokenOr:    "OR",
	parser.TokenPlus:  "+",
	parser.TokenMinus: "-",
	parser.TokenStar:  "*",
	parser.TokenSlash: "/",
	parser.TokenMod:   "%",
	parser.TokenLT:    "<",
	parser.TokenLE:    "<=",
	parser.TokenGT:    ">",
	parser.TokenGE:    ">=",
}

type exprMode int

const (
	defaultExprMode exprMode = iota
	joinExprMode
	letExprMode
)

type exprContext struct {
	source string
	scope  map[string]string
	mode   exprMode
}

func writeExpression(ctx *exprContext, sb *strings.Builder, x parser.Expr) error {
	_ = "STUB: not implemented"
	// Unwrap any parentheses.
	// We manually insert parentheses as needed.
	return nil
}

// Special case: Clickhouse only supports basic equality when comparing left and right columns in a JOIN.
// Drop the coalesce if we might be doing that.
// https://clickhouse.com/docs/en/sql-reference/statements/select/join#on-section-conditions

// writeExpressionMaybeParen writes an expression to sb,
// surrounding it with parentheses if sufficiently complex.
func writeExpressionMaybeParen(ctx *exprContext, sb *strings.Builder, x parser.Expr) error {
	_ = "STUB: not implemented"
	return nil
}

type functionRewrite struct {
	write func(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error

	// needsParens should be true if the output SQL can have a binary operator.
	needsParens bool
}

var knownFunctions struct {
	init sync.Once
	m    map[string]*functionRewrite
}

func initKnownFunctions() map[string]*functionRewrite { _ = "STUB: not implemented"; return nil }

func writeNotFunction(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error {
	_ = "STUB: not implemented"
	return nil
}

func writeNowFunction(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error {
	_ = "STUB: not implemented"
	return nil
}

func writeIsNullFunction(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error {
	_ = "STUB: not implemented"
	return nil
}

func writeIsNotNullFunction(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error {
	_ = "STUB: not implemented"
	return nil
}

func writeStrcatFunction(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error {
	_ = "STUB: not implemented"
	return nil
}

func writeCountFunction(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error {
	_ = "STUB: not implemented"
	return nil
}

func writeCountIfFunction(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error {
	_ = "STUB: not implemented"
	return nil
}

func writeIfFunction(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error {
	_ = "STUB: not implemented"
	return nil
}

func writeToLowerFunction(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error {
	_ = "STUB: not implemented"
	return nil
}

func writeToUpperFunction(ctx *exprContext, sb *strings.Builder, x *parser.CallExpr) error {
	_ = "STUB: not implemented"
	return nil
}

func quoteSQLString(sb *strings.Builder, s string) { _ = "STUB: not implemented"; return }

type compileError struct {
	source string
	span   parser.Span
	err    error
}

func (e *compileError) Error() string { _ = "STUB: not implemented"; return "" }

func (e *compileError) Unwrap() error { _ = "STUB: not implemented"; return nil }

func linecol(source string, pos int) (line, col int) { _ = "STUB: not implemented"; return 0, 0 }
