// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TypedefDecl represents a `typedef <cdecl>;` declaration.
type TypedefDecl interface {
	SingleVarDecl
	typedefDeclNode()
}

type typedefDecl struct {
	doc      CommentGroup
	varDecl  FieldVar
	nodeSpan Span
}

func (*typedefDecl) node()            {}
func (*typedefDecl) declNode()        {}
func (*typedefDecl) typedefDeclNode() {}

// Kind returns KindTypedefDecl.
func (*typedefDecl) Kind() NodeKind { return KindTypedefDecl }

// Span returns the source span of the typedef declaration.
func (t *typedefDecl) Span() Span { return t.nodeSpan }

func (t *typedefDecl) Doc() CommentGroup { return t.doc }
func (t *typedefDecl) Var() FieldVar     { return t.varDecl }
