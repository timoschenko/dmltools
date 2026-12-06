// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// UnaryExpr represents a prefix or postfix unary operation.
type UnaryExpr interface {
	Expr
	Op() TokenKind
	X() Expr
	IsPostfix() bool
	unaryExprNode()
}

type unaryExpr struct {
	op        TokenKind
	x         Expr
	isPostfix bool
	nodeSpan  Span
}

func (*unaryExpr) node()          {}
func (*unaryExpr) exprNode()      {}
func (*unaryExpr) unaryExprNode() {}

// Kind returns KindUnaryExpr.
func (*unaryExpr) Kind() NodeKind { return KindUnaryExpr }

// Span returns the source span of the unary expression.
func (u *unaryExpr) Span() Span { return u.nodeSpan }

func (u *unaryExpr) Op() TokenKind   { return u.op }
func (u *unaryExpr) X() Expr         { return u.x }
func (u *unaryExpr) IsPostfix() bool { return u.isPostfix }
