// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// IndexExpr represents an array indexing expression `X[Index]`.
type IndexExpr struct {
	X        Expr
	Index    Expr
	NodeSpan Span
}

// Span returns the source span of the index expression.
func (i *IndexExpr) Span() Span { return i.NodeSpan }
func (*IndexExpr) exprNode()    {}
