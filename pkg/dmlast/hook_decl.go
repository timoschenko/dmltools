// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// HookDecl represents a `hook(...) name[...];` declaration.
type HookDecl interface {
	Decl
	Documented
	Named
	FieldParamList
	IsShared() bool
	Dims() []Expr
	hookDeclNode()
}

type hookDecl struct {
	doc      CommentGroup
	isShared bool
	params   []FieldVar
	name     Ident
	dims     []Expr
	nodeSpan Span
}

func (*hookDecl) node()         {}
func (*hookDecl) declNode()     {}
func (*hookDecl) hookDeclNode() {}

// Kind returns KindHookDecl.
func (*hookDecl) Kind() NodeKind { return KindHookDecl }

// Span returns the source span of the hook declaration.
func (h *hookDecl) Span() Span { return h.nodeSpan }

func (h *hookDecl) Doc() CommentGroup  { return h.doc }
func (h *hookDecl) IsShared() bool     { return h.isShared }
func (h *hookDecl) Params() []FieldVar { return h.params }
func (h *hookDecl) Name() Ident        { return h.name }
func (h *hookDecl) Dims() []Expr       { return h.dims }
