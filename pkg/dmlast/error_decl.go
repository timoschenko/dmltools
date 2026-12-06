// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ErrorDecl represents a top-level or object-level `error ["msg"];` directive.
type ErrorDecl interface {
	Decl
	Documented
	Message() Expr
	errorDeclNode()
}

type errorDecl struct {
	doc      CommentGroup
	message  Expr
	nodeSpan Span
}

func (*errorDecl) node()          {}
func (*errorDecl) declNode()      {}
func (*errorDecl) errorDeclNode() {}

// Kind returns KindErrorDecl.
func (*errorDecl) Kind() NodeKind { return KindErrorDecl }

// Span returns the source span of the error declaration.
func (e *errorDecl) Span() Span { return e.nodeSpan }

func (e *errorDecl) Doc() CommentGroup { return e.doc }
func (e *errorDecl) Message() Expr     { return e.message }
