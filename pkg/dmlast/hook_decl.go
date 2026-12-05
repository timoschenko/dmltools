// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// HookDecl represents a `hook(...) name[...];` declaration.
type HookDecl struct {
	Doc      *CommentGroup
	IsShared bool
	Params   []*FieldVar
	Name     *Ident
	Dims     []Expr
	NodeSpan Span
}

// Span returns the source span of the hook declaration.
func (h *HookDecl) Span() Span { return h.NodeSpan }
func (*HookDecl) declNode()    {}
