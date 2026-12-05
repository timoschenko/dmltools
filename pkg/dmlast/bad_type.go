// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BadType represents an unparseable or unrecognized type expression.
type BadType struct {
	NodeSpan Span
}

// Span returns the source span of the bad type.
func (b *BadType) Span() Span { return b.NodeSpan }
func (*BadType) typeNode()    {}
