// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TemplateDecl represents a `template <name> ... { ... }` declaration.
type TemplateDecl interface {
	Templated
	Named
	DeclContainer
	templateDeclNode()
}

type templateDecl struct {
	doc       CommentGroup
	name      Ident
	templates []Ident
	decls     []Decl
	nodeSpan  Span
}

func (*templateDecl) node()             {}
func (*templateDecl) declNode()         {}
func (*templateDecl) templateDeclNode() {}

// Kind returns KindTemplateDecl.
func (*templateDecl) Kind() NodeKind { return KindTemplateDecl }

// Span returns the source span of the template declaration.
func (t *templateDecl) Span() Span { return t.nodeSpan }

func (t *templateDecl) Doc() CommentGroup  { return t.doc }
func (t *templateDecl) Name() Ident        { return t.name }
func (t *templateDecl) Templates() []Ident { return t.templates }
func (t *templateDecl) Decls() []Decl      { return t.decls }
