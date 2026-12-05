// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ExportDecl represents an `export <expr> as <expr>;` declaration.
type ExportDecl struct {
	Doc      *CommentGroup
	Expr     Expr
	As       Expr
	NodeSpan Span
}

// Span returns the source span of the export declaration.
func (e *ExportDecl) Span() Span { return e.NodeSpan }
func (*ExportDecl) declNode()    {}
