// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// NewExpr represents a `new Type` allocation expression.
type NewExpr interface {
	Expr
	Typed
	newExprNode()
}

type newExpr struct {
	typ      TypeExpr
	nodeSpan Span
}

func (*newExpr) node()        {}
func (*newExpr) exprNode()    {}
func (*newExpr) newExprNode() {}

// Kind returns KindNewExpr.
func (*newExpr) Kind() NodeKind { return KindNewExpr }

// Span returns the source span of the new expression.
func (n *newExpr) Span() Span { return n.nodeSpan }

func (n *newExpr) Type() TypeExpr { return n.typ }
