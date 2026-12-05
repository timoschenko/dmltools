// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// DesignatedInit represents `.Field = Value` inside a compound initializer.
type DesignatedInit struct {
	Field    *Ident
	Value    Expr
	NodeSpan Span
}

// Span returns the source span of the designated initializer.
func (d *DesignatedInit) Span() Span { return d.NodeSpan }
func (*DesignatedInit) exprNode()    {}
