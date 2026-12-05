// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ArrayDim represents an array dimension `[ident < bound]` or `[ident < ...]`.
type ArrayDim struct {
	Index      *Ident
	Bound      Expr
	IsEllipsis bool
	NodeSpan   Span
}

// Span returns the source span of the array dimension.
func (a *ArrayDim) Span() Span { return a.NodeSpan }
