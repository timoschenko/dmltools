// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CompoundLit represents a C brace initializer `{ Elems... }`.
type CompoundLit struct {
	Elems       []Expr
	HasEllipsis bool
	NodeSpan    Span
}

// Span returns the source span of the compound initializer.
func (c *CompoundLit) Span() Span { return c.NodeSpan }
func (*CompoundLit) exprNode()    {}
