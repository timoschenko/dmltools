// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BadExpr represents an unparseable or unrecognized expression node.
type BadExpr interface {
	Expr
	BadNode
	badExprNode()
}

type badExpr struct {
	nodeSpan Span
}

func (*badExpr) node()        {}
func (*badExpr) exprNode()    {}
func (*badExpr) badNode()     {}
func (*badExpr) badExprNode() {}

// Kind returns KindBadExpr.
func (*badExpr) Kind() NodeKind { return KindBadExpr }

// Span returns the source span of the bad expression.
func (b *badExpr) Span() Span { return b.nodeSpan }
