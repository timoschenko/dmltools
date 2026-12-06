// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ObjectDecl represents a DML object declaration (bank, register, field, etc.).
type ObjectDecl interface {
	Templated
	Named
	DeclContainer
	ObjectKind() ObjectKind
	HasIn() bool
	Dims() []ArrayDim
	Size() Expr
	Offset() Expr
	Bitrange() Bitrange
	Desc() Expr
	HasBody() bool
	objectDeclNode()
}

type objectDecl struct {
	doc       CommentGroup
	kind      ObjectKind
	in        bool
	name      Ident
	dims      []ArrayDim
	size      Expr
	offset    Expr
	bitrange  Bitrange
	templates []Ident
	desc      Expr
	decls     []Decl
	hasBody   bool
	nodeSpan  Span
}

func (*objectDecl) node()           {}
func (*objectDecl) declNode()       {}
func (*objectDecl) objectDeclNode() {}

// Kind returns KindObjectDecl.
func (*objectDecl) Kind() NodeKind { return KindObjectDecl }

// Span returns the source span of the object declaration.
func (o *objectDecl) Span() Span { return o.nodeSpan }

func (o *objectDecl) Doc() CommentGroup      { return o.doc }
func (o *objectDecl) ObjectKind() ObjectKind { return o.kind }
func (o *objectDecl) HasIn() bool            { return o.in }
func (o *objectDecl) Name() Ident            { return o.name }
func (o *objectDecl) Dims() []ArrayDim       { return o.dims }
func (o *objectDecl) Size() Expr             { return o.size }
func (o *objectDecl) Offset() Expr           { return o.offset }
func (o *objectDecl) Bitrange() Bitrange     { return o.bitrange }
func (o *objectDecl) Templates() []Ident     { return o.templates }
func (o *objectDecl) Desc() Expr             { return o.desc }
func (o *objectDecl) Decls() []Decl          { return o.decls }
func (o *objectDecl) HasBody() bool          { return o.hasBody }
