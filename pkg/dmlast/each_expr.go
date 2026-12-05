// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// EachExpr represents `each Template in (In)`.
type EachExpr struct {
	Template *Ident
	In       Expr
	NodeSpan Span
}

// Span returns the source span of the each expression.
func (e *EachExpr) Span() Span { return e.NodeSpan }
func (*EachExpr) exprNode()    {}
