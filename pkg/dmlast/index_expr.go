// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// IndexExpr represents an array indexing expression `X[Index]`.
type IndexExpr interface {
	Expr
	X() Expr
	Index() Expr
	indexExprNode()
}

type indexExpr struct {
	x        Expr
	index    Expr
	nodeSpan Span
}

func (*indexExpr) node()          {}
func (*indexExpr) exprNode()      {}
func (*indexExpr) indexExprNode() {}

// Kind returns KindIndexExpr.
func (*indexExpr) Kind() NodeKind { return KindIndexExpr }

// Span returns the source span of the index expression.
func (i *indexExpr) Span() Span { return i.nodeSpan }

func (i *indexExpr) X() Expr     { return i.x }
func (i *indexExpr) Index() Expr { return i.index }
