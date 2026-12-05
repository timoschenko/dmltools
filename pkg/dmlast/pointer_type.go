// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// PointerType represents a pointer type `*Elem`.
type PointerType struct {
	Elem     TypeExpr
	NodeSpan Span
}

// Span returns the source span of the pointer type.
func (p *PointerType) Span() Span { return p.NodeSpan }
func (*PointerType) typeNode()    {}
