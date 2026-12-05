// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// NewExpr represents a `new Type` allocation expression.
type NewExpr struct {
	Type     TypeExpr
	NodeSpan Span
}

// Span returns the source span of the new expression.
func (n *NewExpr) Span() Span { return n.NodeSpan }
func (*NewExpr) exprNode()    {}
