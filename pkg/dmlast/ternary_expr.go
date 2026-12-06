// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TernaryExpr represents `Cond ? True : False` or `Cond #? True #: False`.
type TernaryExpr interface {
	Expr
	Cond() Expr
	True() Expr
	False() Expr
	IsPreproc() bool
	ternaryExprNode()
}

type ternaryExpr struct {
	cond      Expr
	trueExpr  Expr
	falseExpr Expr
	isPreproc bool
	nodeSpan  Span
}

func (*ternaryExpr) node()            {}
func (*ternaryExpr) exprNode()        {}
func (*ternaryExpr) ternaryExprNode() {}

// Kind returns KindTernaryExpr.
func (*ternaryExpr) Kind() NodeKind { return KindTernaryExpr }

// Span returns the source span of the ternary expression.
func (t *ternaryExpr) Span() Span { return t.nodeSpan }

func (t *ternaryExpr) Cond() Expr      { return t.cond }
func (t *ternaryExpr) True() Expr      { return t.trueExpr }
func (t *ternaryExpr) False() Expr     { return t.falseExpr }
func (t *ternaryExpr) IsPreproc() bool { return t.isPreproc }
