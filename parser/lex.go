// Copyright 2024 RunReveal Inc.
// SPDX-License-Identifier: Apache-2.0

//go:generate stringer -type=TokenKind

package parser

// TokenKind is an enumeration of types of [Token]
// that can be returned by [Scan].
type TokenKind int

// Token kinds.
const (
	// TokenIdentifier is a plain identifier
	// that might be a keyword, depending on position.
	// The Value will be the identifier itself.
	TokenIdentifier TokenKind = 1 + iota
	// TokenQuotedIdentifier is an identifier
	// surrounded by backticks
	// The Value will be the content between the backticks
	// with any double backticks reduced.
	TokenQuotedIdentifier
	// TokenNumber is a numeric literal like "123", "3.14", "1e-9", or "0xdeadbeef".
	// The Value will be a decimal formatted string.
	TokenNumber
	// TokenString is a string literal enclosed by single or double quotes.
	// The Value will be the literal's value (i.e. any escape sequences are evaluated).
	TokenString

	// TokenAnd is the keyword "and".
	// The Value will be the empty string.
	TokenAnd
	// TokenOr is the keyword "or".
	// The Value will be the empty string.
	TokenOr

	// TokenPipe is a single pipe character ("|").
	// The Value will be the empty string.
	TokenPipe
	// TokenDot is a period character (".").
	// The Value will be the empty string.
	TokenDot
	// TokenDot is a comma character (",").
	// The Value will be the empty string.
	TokenComma
	// TokenPlus is a single plus character ("+").
	// The Value will be the empty string.
	TokenPlus
	// TokenMinus is a single hyphen character ("-").
	// The Value will be the empty string.
	TokenMinus
	// TokenStar is a single asterisk character ("*").
	// The Value will be the empty string.
	TokenStar
	// TokenSlash is a single forward slash character ("/").
	// The Value will be the empty string.
	TokenSlash
	// TokenMod is a single percent sign character ("%").
	// The Value will be the empty string.
	TokenMod
	// TokenAssign is a single equals sign character ("=").
	// The Value will be the empty string.
	TokenAssign
	// TokenEq is a sequence of two equals sign characters ("==").
	// The Value will be the empty string.
	TokenEq
	// TokenNE is the sequence "!=", representing an inequality test.
	// The Value will be the empty string.
	TokenNE
	// TokenLT is the less than symbol ("<").
	// The Value will be the empty string.
	TokenLT
	// TokenLE is the less than or equal sequence "<=".
	// The Value will be the empty string.
	TokenLE
	// TokenGT is the greater than symbol (">").
	// The Value will be the empty string.
	TokenGT
	// TokenGE is the greater than or equal sequence ">=".
	// The Value will be the empty string.
	TokenGE
	// TokenCaseInsensitiveEq is the sequence "=~".
	// The Value will be the empty string.
	TokenCaseInsensitiveEq
	// TokenCaseInsensitiveNE is the sequence "!~".
	// The Value will be the empty string.
	TokenCaseInsensitiveNE

	// TokenLParen is a left parenthesis.
	// The Value will be the empty string.
	TokenLParen
	// TokenRParen is a right parenthesis.
	// The Value will be the empty string.
	TokenRParen

	// TokenLBracket is a left bracket ("[").
	// The Value will be the empty string.
	TokenLBracket
	// TokenRBracket is a right bracket ("]").
	// The Value will be the empty string.
	TokenRBracket

	// TokenBy is the keyword "in".
	// The Value will be the empty string.
	TokenIn
	// TokenBy is the keyword "by".
	// The Value will be the empty string.
	TokenBy

	// TokenSemi is the semicolon character (";").
	// The Value will be the empty string.
	TokenSemi

	// TokenError is a marker for a scan error.
	// The Value will contain the error message.
	TokenError TokenKind = -1
)

// Token is a syntactical element in a query.
type Token struct {
	// Kind is the token's type.
	Kind TokenKind
	// Span holds the location of the token.
	Span Span
	// Value contains kind-specific information about the token.
	// See the docs for [TokenKind] for what Value represents.
	Value string
}

func errorToken(span Span, format string, args ...any) Token {
	_ = "STUB: not implemented"
	return *new(Token)
}

type scanner struct {
	s    string
	pos  int
	last int
}

// Scan turns a Pipeline Query Language statement into a sequence of [Token] values.
// Errors will be indicated with the [TokenError] kind.
func Scan(query string) []Token { _ = "STUB: not implemented"; return nil }

// Skip insignificant whitespace.

// TODO(maybe): Turn this into logical inversion?
// KQL seems to use the not() function.

// Check for double-slash comment.

// It's a comment, consume to end of line.

// SplitStatements splits the given string by semicolons.
func SplitStatements(source string) []string { _ = "STUB: not implemented"; return nil }

var keywords = map[string]TokenKind{
	"and": TokenAnd,
	"by":  TokenBy,
	"in":  TokenIn,
	"or":  TokenOr,
}

func (s *scanner) ident() Token {
	_ = "STUB: not implemented"
	return *

	// assume that the caller validated first character
	new(Token)
}

func (s *scanner) quotedIdent() Token { _ = "STUB: not implemented"; return *new(Token) }

// Check if double backtick.

func (s *scanner) numberOrDot() Token { _ = "STUB: not implemented"; return *new(Token) }

// First character.

// Hexadecimal constant.

// Must have at least one subsequent digit to be considered a numeric literal.

// Subsequent decimal digits.

func (s *scanner) numberExponent() (found bool) { _ = "STUB: not implemented"; return false }

// Must have at least one digit.

func normalizeNumberValue(s string) string { _ = "STUB: not implemented"; return "" }

func (s *scanner) string() Token { _ = "STUB: not implemented"; return *new(Token) }

// nil if no escapes encountered

func (s *scanner) next() (rune, bool) { _ = "STUB: not implemented"; return 0, false }

func (s *scanner) prev() { _ = "STUB: not implemented"; return }

func (s *scanner) setPos(pos int) { _ = "STUB: not implemented"; return }

func isAlpha(c rune) bool { _ = "STUB: not implemented"; return false }

func isDigit(c rune) bool { _ = "STUB: not implemented"; return false }

func isHexDigit(c rune) bool { _ = "STUB: not implemented"; return false }
