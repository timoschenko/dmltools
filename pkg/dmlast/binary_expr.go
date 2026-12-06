// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BinaryExpr represents a binary operation `Left Op Right`.
type BinaryExpr interface {
	Expr
	Left() Expr
	Op() TokenKind
	Right() Expr
	binaryExprNode()
}

type binaryExpr struct {
	left     Expr
	op       TokenKind
	right    Expr
	nodeSpan Span
}

func (*binaryExpr) node()           {}
func (*binaryExpr) exprNode()       {}
func (*binaryExpr) binaryExprNode() {}

// Kind returns KindBinaryExpr.
func (*binaryExpr) Kind() NodeKind { return KindBinaryExpr }

// Span returns the source span of the binary expression.
func (b *binaryExpr) Span() Span { return b.nodeSpan }

func (b *binaryExpr) Left() Expr    { return b.left }
func (b *binaryExpr) Op() TokenKind { return b.op }
func (b *binaryExpr) Right() Expr   { return b.right }
