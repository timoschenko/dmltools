// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// StringifyExpr represents a `stringify(X)` expression.
type StringifyExpr interface {
	Expr
	X() Expr
	stringifyExprNode()
}

type stringifyExpr struct {
	x        Expr
	nodeSpan Span
}

func (*stringifyExpr) node()              {}
func (*stringifyExpr) exprNode()          {}
func (*stringifyExpr) stringifyExprNode() {}

// Kind returns KindStringifyExpr.
func (*stringifyExpr) Kind() NodeKind { return KindStringifyExpr }

// Span returns the source span of the stringify expression.
func (s *stringifyExpr) Span() Span { return s.nodeSpan }

func (s *stringifyExpr) X() Expr { return s.x }
