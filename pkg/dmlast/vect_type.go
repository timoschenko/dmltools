// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// VectType represents a DML `vect` type modifier applied to Elem.
type VectType struct {
	Elem     TypeExpr
	NodeSpan Span
}

// Span returns the source span of the vect type.
func (v *VectType) Span() Span { return v.NodeSpan }
func (*VectType) typeNode()    {}
