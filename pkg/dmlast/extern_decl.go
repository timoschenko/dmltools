// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ExternDecl represents an `extern [typedef] <cdecl>;` declaration.
type ExternDecl struct {
	Doc       *CommentGroup
	IsTypedef bool
	Var       *FieldVar
	NodeSpan  Span
}

// Span returns the source span of the extern declaration.
func (e *ExternDecl) Span() Span { return e.NodeSpan }
func (*ExternDecl) declNode()    {}
