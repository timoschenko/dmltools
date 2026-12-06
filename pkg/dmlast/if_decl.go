// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// IfDecl represents a compile-time `#if (...) { ... } #else ...` block at
// top-level or inside an object declaration.
type IfDecl interface {
	Decl
	Documented
	Cond() Expr
	Then() []Decl
	ElseIf() IfDecl
	Else() []Decl
	ifDeclNode()
}

type ifDecl struct {
	doc      CommentGroup
	cond     Expr
	thenDecl []Decl
	elseIf   IfDecl
	elseDecl []Decl
	nodeSpan Span
}

func (*ifDecl) node()       {}
func (*ifDecl) declNode()   {}
func (*ifDecl) ifDeclNode() {}

// Kind returns KindIfDecl.
func (*ifDecl) Kind() NodeKind { return KindIfDecl }

// Span returns the source span of the `#if` declaration.
func (i *ifDecl) Span() Span { return i.nodeSpan }

func (i *ifDecl) Doc() CommentGroup { return i.doc }
func (i *ifDecl) Cond() Expr        { return i.cond }
func (i *ifDecl) Then() []Decl      { return i.thenDecl }
func (i *ifDecl) ElseIf() IfDecl    { return i.elseIf }
func (i *ifDecl) Else() []Decl      { return i.elseDecl }
