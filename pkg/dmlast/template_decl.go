// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TemplateDecl represents a `template <name> ... { ... }` declaration.
type TemplateDecl struct {
	Doc       *CommentGroup
	Name      *Ident
	Templates []*Ident
	Body      []Decl
	NodeSpan  Span
}

// Span returns the source span of the template declaration.
func (t *TemplateDecl) Span() Span { return t.NodeSpan }
func (*TemplateDecl) declNode()    {}
