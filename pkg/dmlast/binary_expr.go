// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BinaryExpr represents a binary operation `Left Op Right`.
type BinaryExpr struct {
	Left     Expr
	Op       TokenKind
	Right    Expr
	NodeSpan Span
}

// Span returns the source span of the binary expression.
func (b *BinaryExpr) Span() Span { return b.NodeSpan }
func (*BinaryExpr) exprNode()    {}
