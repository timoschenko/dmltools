// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CCodeDecl represents a `header %{ ... %}`, `_header %{ ... %}`, or
// `footer %{ ... %}` block.
type CCodeDecl struct {
	Doc      *CommentGroup
	Kind     CCodeKind
	NodeSpan Span
}

// Span returns the source span of the C code block.
func (c *CCodeDecl) Span() Span { return c.NodeSpan }
func (*CCodeDecl) declNode()    {}
