// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// LogGroupDecl represents a `loggroup <ident>;` declaration.
type LogGroupDecl interface {
	Decl
	Documented
	Named
	logGroupDeclNode()
}

type logGroupDecl struct {
	doc      CommentGroup
	name     Ident
	nodeSpan Span
}

func (*logGroupDecl) node()             {}
func (*logGroupDecl) declNode()         {}
func (*logGroupDecl) logGroupDeclNode() {}

// Kind returns KindLogGroupDecl.
func (*logGroupDecl) Kind() NodeKind { return KindLogGroupDecl }

// Span returns the source span of the loggroup declaration.
func (l *logGroupDecl) Span() Span { return l.nodeSpan }

func (l *logGroupDecl) Doc() CommentGroup { return l.doc }
func (l *logGroupDecl) Name() Ident       { return l.name }
