// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// IsTemplateDecl represents a standalone `is <templates>;` statement.
type IsTemplateDecl interface {
	Templated
	isTemplateDeclNode()
}

type isTemplateDecl struct {
	doc       CommentGroup
	templates []Ident
	nodeSpan  Span
}

func (*isTemplateDecl) node()               {}
func (*isTemplateDecl) declNode()           {}
func (*isTemplateDecl) isTemplateDeclNode() {}

// Kind returns KindIsTemplateDecl.
func (*isTemplateDecl) Kind() NodeKind { return KindIsTemplateDecl }

// Span returns the source span of the `is` declaration.
func (i *isTemplateDecl) Span() Span { return i.nodeSpan }

func (i *isTemplateDecl) Doc() CommentGroup  { return i.doc }
func (i *isTemplateDecl) Templates() []Ident { return i.templates }
