// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TernaryExpr represents `Cond ? True : False` or `Cond #? True #: False`.
type TernaryExpr struct {
	Cond      Expr
	True      Expr
	False     Expr
	IsPreproc bool
	NodeSpan  Span
}

// Span returns the source span of the ternary expression.
func (t *TernaryExpr) Span() Span { return t.NodeSpan }
func (*TernaryExpr) exprNode()    {}
