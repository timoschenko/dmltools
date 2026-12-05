// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TypedefDecl represents a `typedef <cdecl>;` declaration.
type TypedefDecl struct {
	Doc      *CommentGroup
	Var      *FieldVar
	NodeSpan Span
}

// Span returns the source span of the typedef declaration.
func (t *TypedefDecl) Span() Span { return t.NodeSpan }
func (*TypedefDecl) declNode()    {}
