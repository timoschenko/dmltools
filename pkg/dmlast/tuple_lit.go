// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TupleLit represents a parenthesized tuple initializer `(a, b, ...)`.
type TupleLit struct {
	Elems    []Expr
	NodeSpan Span
}

// Span returns the source span of the tuple literal.
func (t *TupleLit) Span() Span { return t.NodeSpan }
func (*TupleLit) exprNode()    {}
