// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ParenExpr represents a parenthesized expression `(X)`.
type ParenExpr interface {
	Expr
	X() Expr
	parenExprNode()
}

type parenExpr struct {
	x        Expr
	nodeSpan Span
}

func (*parenExpr) node()          {}
func (*parenExpr) exprNode()      {}
func (*parenExpr) parenExprNode() {}

// Kind returns KindParenExpr.
func (*parenExpr) Kind() NodeKind { return KindParenExpr }

// Span returns the source span of the parenthesized expression.
func (p *parenExpr) Span() Span { return p.nodeSpan }

func (p *parenExpr) X() Expr { return p.x }
