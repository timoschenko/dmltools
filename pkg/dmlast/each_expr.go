// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// EachExpr represents `each Template in (In)`.
type EachExpr interface {
	Expr
	TemplateRef
	In() Expr
	eachExprNode()
}

type eachExpr struct {
	template Ident
	in       Expr
	nodeSpan Span
}

func (*eachExpr) node()         {}
func (*eachExpr) exprNode()     {}
func (*eachExpr) eachExprNode() {}

// Kind returns KindEachExpr.
func (*eachExpr) Kind() NodeKind { return KindEachExpr }

// Span returns the source span of the each expression.
func (e *eachExpr) Span() Span { return e.nodeSpan }

func (e *eachExpr) Template() Ident { return e.template }
func (e *eachExpr) In() Expr        { return e.in }
