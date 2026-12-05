// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CastExpr represents a `cast(X, Type)` expression.
type CastExpr struct {
	X        Expr
	Type     TypeExpr
	NodeSpan Span
}

// Span returns the source span of the cast expression.
func (c *CastExpr) Span() Span { return c.NodeSpan }
func (*CastExpr) exprNode()    {}
