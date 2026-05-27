// Copyright 2024 RunReveal Inc.
// SPDX-License-Identifier: Apache-2.0

package parser

// A Span is a reference contiguous sequence of bytes in a query.
type Span struct {
	// Start is the index of the first byte of the span,
	// relative to the beginning of the query.
	Start int
	// End is the end index of the span (exclusive),
	// relative to the beginning of the query.
	End int
}

func newSpan(start, end int) Span { _ = "STUB: not implemented"; return *new(Span) }

func indexSpan(i int) Span { _ = "STUB: not implemented"; return *new(Span) }

func nullSpan() Span { _ = "STUB: not implemented"; return *new(Span) }

// IsValid reports whether the span has a non-negative length
// and non-negative indices.
func (span Span) IsValid() bool { _ = "STUB: not implemented"; return false }

// Len returns the length of the span
// or zero if the span is invalid.
func (span Span) Len() int { _ = "STUB: not implemented"; return 0 }

// String formats the span indices as a mathematical range like "[12,34)".
func (span Span) String() string { _ = "STUB: not implemented"; return "" }

func unionSpans(spans ...Span) Span { _ = "STUB: not implemented"; return *new(Span) }

func spanString(s string, span Span) string { _ = "STUB: not implemented"; return "" }
