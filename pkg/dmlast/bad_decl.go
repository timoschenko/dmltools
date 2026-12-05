// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BadDecl represents an unparseable or unrecognized declaration node.
type BadDecl struct {
	NodeSpan Span
}

// Span returns the source span of the bad declaration.
func (b *BadDecl) Span() Span { return b.NodeSpan }
func (*BadDecl) declNode()    {}
