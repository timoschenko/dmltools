// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BasicLit represents a numeric, char, or string literal expression.
type BasicLit struct {
	Kind     TokenKind
	Value    string
	TokIdx   int
	NodeSpan Span
}

// Span returns the source span of the literal.
func (b *BasicLit) Span() Span { return b.NodeSpan }
func (*BasicLit) exprNode()    {}
