// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// IfDecl represents a compile-time `#if (...) { ... } #else ...` block at
// top-level or inside an object declaration.
type IfDecl struct {
	Doc      *CommentGroup
	Cond     Expr
	Body     []Decl
	ElseIf   *IfDecl
	Else     []Decl
	NodeSpan Span
}

// Span returns the source span of the `#if` declaration.
func (i *IfDecl) Span() Span { return i.NodeSpan }
func (*IfDecl) declNode()    {}
