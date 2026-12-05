// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// InEachDecl represents an `in each <templates> { ... }` block.
type InEachDecl struct {
	Doc           *CommentGroup
	Templates     []*Ident
	Paren         bool
	TemplatesSpan Span
	Body          []Decl
	NodeSpan      Span
}

// Span returns the source span of the `in each` block.
func (i *InEachDecl) Span() Span { return i.NodeSpan }
func (*InEachDecl) declNode()    {}
