// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// InEachDecl represents an `in each <templates> { ... }` block.
type InEachDecl interface {
	Templated
	DeclContainer
	HasParen() bool
	TemplatesSpan() Span
	inEachDeclNode()
}

type inEachDecl struct {
	doc           CommentGroup
	templates     []Ident
	paren         bool
	templatesSpan Span
	decls         []Decl
	nodeSpan      Span
}

func (*inEachDecl) node()           {}
func (*inEachDecl) declNode()       {}
func (*inEachDecl) inEachDeclNode() {}

// Kind returns KindInEachDecl.
func (*inEachDecl) Kind() NodeKind { return KindInEachDecl }

// Span returns the source span of the `in each` block.
func (i *inEachDecl) Span() Span { return i.nodeSpan }

func (i *inEachDecl) Doc() CommentGroup   { return i.doc }
func (i *inEachDecl) Templates() []Ident  { return i.templates }
func (i *inEachDecl) HasParen() bool      { return i.paren }
func (i *inEachDecl) TemplatesSpan() Span { return i.templatesSpan }
func (i *inEachDecl) Decls() []Decl       { return i.decls }
