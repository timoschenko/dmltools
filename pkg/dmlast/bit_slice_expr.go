// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BitSliceExpr represents a bit-slicing expression `X[MSB:LSB, Endian]`.
type BitSliceExpr interface {
	Expr
	X() Expr
	MSB() Expr
	LSB() Expr
	Endian() Ident
	bitSliceExprNode()
}

type bitSliceExpr struct {
	x        Expr
	msb      Expr
	lsb      Expr
	endian   Ident
	nodeSpan Span
}

func (*bitSliceExpr) node()             {}
func (*bitSliceExpr) exprNode()         {}
func (*bitSliceExpr) bitSliceExprNode() {}

// Kind returns KindBitSliceExpr.
func (*bitSliceExpr) Kind() NodeKind { return KindBitSliceExpr }

// Span returns the source span of the bit-slice expression.
func (b *bitSliceExpr) Span() Span { return b.nodeSpan }

func (b *bitSliceExpr) X() Expr       { return b.x }
func (b *bitSliceExpr) MSB() Expr     { return b.msb }
func (b *bitSliceExpr) LSB() Expr     { return b.lsb }
func (b *bitSliceExpr) Endian() Ident { return b.endian }
