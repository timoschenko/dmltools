// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BitSliceExpr represents a bit-slicing expression `X[MSB:LSB, Endian]`.
type BitSliceExpr struct {
	X        Expr
	MSB      Expr
	LSB      Expr
	Endian   *Ident
	NodeSpan Span
}

// Span returns the source span of the bit-slice expression.
func (b *BitSliceExpr) Span() Span { return b.NodeSpan }
func (*BitSliceExpr) exprNode()    {}
