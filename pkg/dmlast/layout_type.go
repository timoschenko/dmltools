// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// LayoutType represents a `layout "endian" { Fields... }` type.
type LayoutType struct {
	Endian   Expr
	Fields   []*FieldVar
	NodeSpan Span
}

// Span returns the source span of the layout type.
func (l *LayoutType) Span() Span { return l.NodeSpan }
func (*LayoutType) typeNode()    {}
