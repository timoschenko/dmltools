// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// UnaryExpr represents a prefix or postfix unary operation.
type UnaryExpr struct {
	Op        TokenKind
	X         Expr
	IsPostfix bool
	NodeSpan  Span
}

// Span returns the source span of the unary expression.
func (u *UnaryExpr) Span() Span { return u.NodeSpan }
func (*UnaryExpr) exprNode()    {}
