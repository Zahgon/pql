// Copyright 2024 RunReveal Inc.
// SPDX-License-Identifier: Apache-2.0

package parser

// Node is the interface implemented by all AST node types.
type Node interface {
	Span() Span
}

func nodeSpan(n Node) Span { _ = "STUB: not implemented"; return *new(Span) }

func nodeSliceSpan[T Node](nodes []T) Span { _ = "STUB: not implemented"; return *new(Span) }

// An Ident node represents an identifier.
//
// Ident does not implement [Expr], but [QualifiedIdent] does.
// You can use [*Ident.AsQualified] to convert an *Ident to a *QualifiedIdent.
type Ident struct {
	Name     string
	NameSpan Span

	// Quoted is true if the identifier is quoted.
	Quoted bool
}

func (id *Ident) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// AsQualified converts the identifier to a [QualifiedIdent] with a single part.
func (id *Ident) AsQualified() *QualifiedIdent { _ = "STUB: not implemented"; return nil }

// A QualifiedIdent is one or more dot-separated identifiers.
type QualifiedIdent struct {
	Parts []*Ident
}

func (id *QualifiedIdent) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

func (id *QualifiedIdent) expression() { _ = "STUB: not implemented"; return }

type Statement interface {
	Node
	statement()
}

// TabularExpr is a query expression that produces a table.
// It implements [Statement].
type TabularExpr struct {
	Source    TabularDataSource
	Operators []TabularOperator
}

func (x *TabularExpr) statement() { _ = "STUB: not implemented"; return }

func (x *TabularExpr) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// TabularDataSource is the interface implemented by all AST node types
// that can be used as the data source of a [TabularExpr].
// At the moment, this can only be a [TableRef].
type TabularDataSource interface {
	Node
	tabularDataSource()
}

// A TableRef node refers to a specific table.
// It implements [TabularDataSource].
type TableRef struct {
	Table *Ident
}

func (ref *TableRef) tabularDataSource() { _ = "STUB: not implemented"; return }

func (ref *TableRef) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// TabularOperator is the interface implemented by all AST node types
// that can be used as operators in a [TabularExpr].
type TabularOperator interface {
	Node
	tabularOperator()
}

// CountOperator represents a `| count` operator in a [TabularExpr].
// It implements [TabularOperator].
type CountOperator struct {
	Pipe    Span
	Keyword Span
}

func (op *CountOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *CountOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// WhereOperator represents a `| where` operator in a [TabularExpr].
// It implements [TabularOperator].
type WhereOperator struct {
	Pipe      Span
	Keyword   Span
	Predicate Expr
}

func (op *WhereOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *WhereOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// SortOperator represents a `| sort by` operator in a [TabularExpr].
// It implements [TabularOperator].
type SortOperator struct {
	Pipe    Span
	Keyword Span
	Terms   []*SortTerm
}

func (op *SortOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *SortOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// SortTerm is a single sort constraint in the [SortOperator].
type SortTerm struct {
	X           Expr
	Asc         bool
	AscDescSpan Span
	NullsFirst  bool
	NullsSpan   Span
}

func (term *SortTerm) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// TakeOperator represents a `| take` operator in a [TabularExpr].
// It implements [TabularOperator].
type TakeOperator struct {
	Pipe     Span
	Keyword  Span
	RowCount Expr
}

func (op *TakeOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *TakeOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// TopOperator represents a `| top` operator in a [TabularExpr].
// It implements [TabularOperator].
type TopOperator struct {
	Pipe     Span
	Keyword  Span
	RowCount Expr
	By       Span
	Col      *SortTerm
}

func (op *TopOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *TopOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// ProjectOperator represents a `| project` operator in a [TabularExpr].
// It implements [TabularOperator].
type ProjectOperator struct {
	Pipe    Span
	Keyword Span
	Cols    []*ProjectColumn
}

func (op *ProjectOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *ProjectOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// A ProjectColumn is a single column term in a [ProjectOperator].
// It consists of a column name,
// optionally followed by an expression specifying how to compute the column.
// If the expression is omitted, it is equivalent to using the Name as the expression.
type ProjectColumn struct {
	Name   *Ident
	Assign Span
	X      Expr
}

func (op *ProjectColumn) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// ExtendOperator represents a `| extend` operator in a [TabularExpr].
// It implements [TabularOperator].
type ExtendOperator struct {
	Pipe    Span
	Keyword Span
	Cols    []*ExtendColumn
}

func (op *ExtendOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *ExtendOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// A ExtendColumn is a single column term in a [ExtendOperator].
// It consists of an expression, optionally preceded by a column name.
// If the column name is omitted, one is derived from the expression.
type ExtendColumn struct {
	Name   *Ident
	Assign Span
	X      Expr
}

func (op *ExtendColumn) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// SummarizeOperator represents a `| summarize` operator in a [TabularExpr].
// It implements [TabularOperator].
type SummarizeOperator struct {
	Pipe    Span
	Keyword Span
	Cols    []*SummarizeColumn
	By      Span
	GroupBy []*SummarizeColumn
}

func (op *SummarizeOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *SummarizeOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// A SummarizeColumn is a single column term in a [SummarizeOperator].
// It consists of an expression, optionally preceded by a column name.
// If the column name is omitted, one is derived from the expression.
type SummarizeColumn struct {
	Name   *Ident
	Assign Span
	X      Expr
}

func (op *SummarizeColumn) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// JoinOperator represents a `| join` operator in a [TabularExpr].
// It implements [TabularOperator].
type JoinOperator struct {
	Pipe    Span
	Keyword Span

	Kind       Span
	KindAssign Span
	// Flavor is the type of join to use.
	// If absent, innerunique is implied.
	Flavor *Ident

	Lparen Span
	Right  *TabularExpr
	Rparen Span

	On Span
	// Conditions is one or more AND-ed conditions.
	// If the expression is a single identifier x,
	// then it is treated as equivalent to "$left.x == $right.x".
	Conditions []Expr
}

func (op *JoinOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *JoinOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// AsOperator represents a `| as` operator in a [TabularExpr].
// It implements [TabularOperator].
type AsOperator struct {
	Pipe    Span
	Keyword Span
	Name    *Ident
}

func (op *AsOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *AsOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// Expr is the interface implemented by all expression AST node types.
type Expr interface {
	Node
	expression()
}

// A BinaryExpr represents a binary expression.
type BinaryExpr struct {
	X      Expr
	OpSpan Span
	Op     TokenKind
	Y      Expr
}

func (expr *BinaryExpr) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

func (expr *BinaryExpr) expression() {
	_ = "STUB: not implemented"

	// A UnaryExpr represents a unary expression.
	return
}

type UnaryExpr struct {
	OpSpan Span
	Op     TokenKind
	X      Expr
}

func (expr *UnaryExpr) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

func (expr *UnaryExpr) expression() {
	_ = "STUB: not implemented"

	// An InExpr represents an "in" operator expression.
	return
}

type InExpr struct {
	X      Expr
	In     Span
	Lparen Span
	Vals   []Expr
	Rparen Span
}

func (expr *InExpr) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

func (expr *InExpr) expression() {
	_ = "STUB: not implemented"

	// A ParenExpr represents a parenthized expression.
	return
}

type ParenExpr struct {
	Lparen Span
	X      Expr
	Rparen Span
}

func (expr *ParenExpr) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

func (expr *ParenExpr) expression() {
	_ = "STUB: not implemented"

	// A BasicLit node represents a numeric or string literal.
	return
}

type BasicLit struct {
	ValueSpan Span
	Kind      TokenKind // [TokenNumber] or [TokenString]
	Value     string
}

func (lit *BasicLit) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// IsFloat reports whether the literal is a floating point literal.
func (lit *BasicLit) IsFloat() bool { _ = "STUB: not implemented"; return false }

// IsInteger reports whether the literal is a integer literal.
func (lit *BasicLit) IsInteger() bool { _ = "STUB: not implemented"; return false }

// Uint64 returns the numeric value of the literal as an unsigned integer.
// It returns 0 if the literal's kind is not [TokenNumber].
func (lit *BasicLit) Uint64() uint64 { _ = "STUB: not implemented"; return 0 }

// Float64 returns the numeric value of the literal as an unsigned integer.
// It returns 0 if the literal's kind is not [TokenNumber].
func (lit *BasicLit) Float64() float64 { _ = "STUB: not implemented"; return 0 }

func (lit *BasicLit) expression() {
	_ = "STUB: not implemented"

	// A CallExpr node represents an unquoted identifier followed by an argument list.
	return
}

type CallExpr struct {
	Func   *Ident
	Lparen Span
	Args   []Expr
	Rparen Span
}

func (call *CallExpr) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

func (call *CallExpr) expression() {
	_ = "STUB: not implemented"

	// An IndexExpr node represents an array or map index.
	return
}

type IndexExpr struct {
	X      Expr
	Lbrack Span
	Index  Expr
	Rbrack Span
}

func (idx *IndexExpr) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

func (idx *IndexExpr) expression() {
	_ = "STUB: not implemented"

	// A LetStatement node represents a let statement,
	// assigning an expression to a name.
	// It implements [Statement].
	return
}

type LetStatement struct {
	Keyword Span
	Name    *Ident
	Assign  Span
	X       Expr
}

func (stmt *LetStatement) statement() { _ = "STUB: not implemented"; return }

func (stmt *LetStatement) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// RenderOperator represents a `| render` operator in a [TabularExpr].
// It implements [TabularOperator].
type RenderOperator struct {
	Pipe      Span
	Keyword   Span
	ChartType *Ident

	// Optional properties
	With   Span // Span for 'with' keyword if present
	Lparen Span // Opening parenthesis for properties
	Props  []*RenderProperty
	Rparen Span // Closing parenthesis for properties
}

// RenderProperty represents a single property in the render operator's
// with clause, like "title='My Chart'" or "kind=stacked"
type RenderProperty struct {
	Name   *Ident
	Assign Span
	Value  Expr
}

func (op *RenderProperty) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

func (op *RenderOperator) tabularOperator() { _ = "STUB: not implemented"; return }

func (op *RenderOperator) Span() Span { _ = "STUB: not implemented"; return *new(Span) }

// Walk traverses an AST in depth-first order.
// If the visit function returns true for a node,
// the visit function will be called for its children.
func Walk(n Node, visit func(n Node) bool) { _ = "STUB: not implemented"; return }

// Skipping Flavor because it's more of a keyword on the operator than anything else.

// Skipping Func because it's flat.

// Add to Walk function's switch statement:
