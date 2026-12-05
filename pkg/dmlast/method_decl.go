// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// MethodDecl represents a method declaration or definition.
type MethodDecl struct {
	Doc        *CommentGroup
	Name       *Ident
	Qualifiers MethodQualifiers
	Params     []*ParamVar
	Results    []*ParamVar
	Throws     bool
	Default    bool
	Body       *BlockStmt
	NodeSpan   Span
}

// Span returns the source span of the method declaration.
func (m *MethodDecl) Span() Span { return m.NodeSpan }
func (*MethodDecl) declNode()    {}
