// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ConstantDecl represents a `constant <ident> = <expr>;` declaration.
type ConstantDecl struct {
	Doc      *CommentGroup
	Name     *Ident
	Value    Expr
	NodeSpan Span
}

// Span returns the source span of the constant declaration.
func (c *ConstantDecl) Span() Span { return c.NodeSpan }
func (*ConstantDecl) declNode()    {}
