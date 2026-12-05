// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TypeofType represents a `typeof expr` or `typeof(expr)` type.
type TypeofType struct {
	Expr     Expr
	NodeSpan Span
}

// Span returns the source span of the typeof type.
func (t *TypeofType) Span() Span { return t.NodeSpan }
func (*TypeofType) typeNode()    {}
