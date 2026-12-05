// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// IsTemplateDecl represents a standalone `is <templates>;` statement.
type IsTemplateDecl struct {
	Doc       *CommentGroup
	Templates []*Ident
	NodeSpan  Span
}

// Span returns the source span of the `is` declaration.
func (i *IsTemplateDecl) Span() Span { return i.NodeSpan }
func (*IsTemplateDecl) declNode()    {}
