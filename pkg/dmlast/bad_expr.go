// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BadExpr represents an unparseable or unrecognized expression node.
type BadExpr struct {
	NodeSpan Span
}

// Span returns the source span of the bad expression.
func (b *BadExpr) Span() Span { return b.NodeSpan }
func (*BadExpr) exprNode()    {}
