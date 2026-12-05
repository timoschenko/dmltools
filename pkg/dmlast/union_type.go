// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// UnionType represents a `union [Tag] [{ Fields... }]` type.
type UnionType struct {
	Tag      *Ident
	HasBody  bool
	Fields   []*FieldVar
	NodeSpan Span
}

// Span returns the source span of the union type.
func (u *UnionType) Span() Span { return u.NodeSpan }
func (*UnionType) typeNode()    {}
