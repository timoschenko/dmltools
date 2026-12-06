// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ExternDecl represents an `extern [typedef] <cdecl>;` declaration.
type ExternDecl interface {
	SingleVarDecl
	IsTypedef() bool
	externDeclNode()
}

type externDecl struct {
	doc       CommentGroup
	isTypedef bool
	varDecl   FieldVar
	nodeSpan  Span
}

func (*externDecl) node()           {}
func (*externDecl) declNode()       {}
func (*externDecl) externDeclNode() {}

// Kind returns KindExternDecl.
func (*externDecl) Kind() NodeKind { return KindExternDecl }

// Span returns the source span of the extern declaration.
func (e *externDecl) Span() Span { return e.nodeSpan }

func (e *externDecl) Doc() CommentGroup { return e.doc }
func (e *externDecl) IsTypedef() bool   { return e.isTypedef }
func (e *externDecl) Var() FieldVar     { return e.varDecl }
