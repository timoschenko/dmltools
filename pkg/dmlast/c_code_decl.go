// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CCodeDecl represents a `header %{ ... %}`, `_header %{ ... %}`, or
// `footer %{ ... %}` block.
type CCodeDecl interface {
	Decl
	Documented
	CCodeKind() CCodeKind
	cCodeDeclNode()
}

type cCodeDecl struct {
	doc      CommentGroup
	kind     CCodeKind
	nodeSpan Span
}

func (*cCodeDecl) node()          {}
func (*cCodeDecl) declNode()      {}
func (*cCodeDecl) cCodeDeclNode() {}

// Kind returns KindCCodeDecl.
func (*cCodeDecl) Kind() NodeKind { return KindCCodeDecl }

// Span returns the source span of the C code block.
func (c *cCodeDecl) Span() Span { return c.nodeSpan }

func (c *cCodeDecl) Doc() CommentGroup    { return c.doc }
func (c *cCodeDecl) CCodeKind() CCodeKind { return c.kind }
