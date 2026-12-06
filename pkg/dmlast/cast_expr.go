// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CastExpr represents a `cast(X, Type)` expression.
type CastExpr interface {
	Expr
	Typed
	X() Expr
	castExprNode()
}

type castExpr struct {
	x        Expr
	typ      TypeExpr
	nodeSpan Span
}

func (*castExpr) node()         {}
func (*castExpr) exprNode()     {}
func (*castExpr) castExprNode() {}

// Kind returns KindCastExpr.
func (*castExpr) Kind() NodeKind { return KindCastExpr }

// Span returns the source span of the cast expression.
func (c *castExpr) Span() Span { return c.nodeSpan }

func (c *castExpr) X() Expr        { return c.x }
func (c *castExpr) Type() TypeExpr { return c.typ }
