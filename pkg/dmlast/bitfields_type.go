// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BitfieldsType represents a `bitfields N { Fields... }` type.
type BitfieldsType struct {
	Width    Expr
	Fields   []*FieldVar
	NodeSpan Span
}

// Span returns the source span of the bitfields type.
func (b *BitfieldsType) Span() Span { return b.NodeSpan }
func (*BitfieldsType) typeNode()    {}
