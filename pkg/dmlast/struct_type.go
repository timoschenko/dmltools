// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// StructType represents a `struct [Tag] [{ Fields... }]` type.
type StructType struct {
	Tag      *Ident
	HasBody  bool
	Fields   []*FieldVar
	NodeSpan Span
}

// Span returns the source span of the struct type.
func (s *StructType) Span() Span { return s.NodeSpan }
func (*StructType) typeNode()    {}
