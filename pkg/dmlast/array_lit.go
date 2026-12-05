// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ArrayLit represents an array literal `[Elems...]`.
type ArrayLit struct {
	Elems    []Expr
	NodeSpan Span
}

// Span returns the source span of the array literal.
func (a *ArrayLit) Span() Span { return a.NodeSpan }
func (*ArrayLit) exprNode()    {}
