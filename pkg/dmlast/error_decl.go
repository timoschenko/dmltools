// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ErrorDecl represents a top-level or object-level `error ["msg"];` directive.
type ErrorDecl struct {
	Doc      *CommentGroup
	Message  Expr
	NodeSpan Span
}

// Span returns the source span of the error declaration.
func (e *ErrorDecl) Span() Span { return e.NodeSpan }
func (*ErrorDecl) declNode()    {}
