// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CallExpr represents a function or method call `Fun(Args...)`.
type CallExpr interface {
	Expr
	Fun() Expr
	Args() []Expr
	callExprNode()
}

type callExpr struct {
	fun      Expr
	args     []Expr
	nodeSpan Span
}

func (*callExpr) node()         {}
func (*callExpr) exprNode()     {}
func (*callExpr) callExprNode() {}

// Kind returns KindCallExpr.
func (*callExpr) Kind() NodeKind { return KindCallExpr }

// Span returns the source span of the call expression.
func (c *callExpr) Span() Span { return c.nodeSpan }

func (c *callExpr) Fun() Expr    { return c.fun }
func (c *callExpr) Args() []Expr { return c.args }
