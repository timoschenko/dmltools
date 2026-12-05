// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ParenExpr represents a parenthesized expression `(X)`.
type ParenExpr struct {
	X        Expr
	NodeSpan Span
}

// Span returns the source span of the parenthesized expression.
func (p *ParenExpr) Span() Span { return p.NodeSpan }
func (*ParenExpr) exprNode()    {}
