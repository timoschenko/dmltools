// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ImportDecl represents an `import "<path>";` declaration.
type ImportDecl struct {
	Doc      *CommentGroup
	Path     string
	RawPath  string
	PathSpan Span
	NodeSpan Span
}

// Span returns the source span of the import declaration.
func (i *ImportDecl) Span() Span { return i.NodeSpan }
func (*ImportDecl) declNode()    {}
