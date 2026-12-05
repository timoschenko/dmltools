// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// StringifyExpr represents a `stringify(X)` expression.
type StringifyExpr struct {
	X        Expr
	NodeSpan Span
}

// Span returns the source span of the stringify expression.
func (s *StringifyExpr) Span() Span { return s.NodeSpan }
func (*StringifyExpr) exprNode()    {}
