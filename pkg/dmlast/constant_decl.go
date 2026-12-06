// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ConstantDecl represents a `constant <ident> = <expr>;` declaration.
type ConstantDecl interface {
	Decl
	Documented
	Named
	Value() Expr
	constantDeclNode()
}

type constantDecl struct {
	doc      CommentGroup
	name     Ident
	value    Expr
	nodeSpan Span
}

func (*constantDecl) node()             {}
func (*constantDecl) declNode()         {}
func (*constantDecl) constantDeclNode() {}

// Kind returns KindConstantDecl.
func (*constantDecl) Kind() NodeKind { return KindConstantDecl }

// Span returns the source span of the constant declaration.
func (c *constantDecl) Span() Span { return c.nodeSpan }

func (c *constantDecl) Doc() CommentGroup { return c.doc }
func (c *constantDecl) Name() Ident       { return c.name }
func (c *constantDecl) Value() Expr       { return c.value }
