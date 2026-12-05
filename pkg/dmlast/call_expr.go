// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CallExpr represents a function or method call `Fun(Args...)`.
type CallExpr struct {
	Fun      Expr
	Args     []Expr
	NodeSpan Span
}

// Span returns the source span of the call expression.
func (c *CallExpr) Span() Span { return c.NodeSpan }
func (*CallExpr) exprNode()    {}
