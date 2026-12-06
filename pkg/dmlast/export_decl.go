// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ExportDecl represents an `export <expr> as <expr>;` declaration.
type ExportDecl interface {
	Decl
	Documented
	Expr() Expr
	As() Expr
	exportDeclNode()
}

type exportDecl struct {
	doc      CommentGroup
	expr     Expr
	as       Expr
	nodeSpan Span
}

func (*exportDecl) node()           {}
func (*exportDecl) declNode()       {}
func (*exportDecl) exportDeclNode() {}

// Kind returns KindExportDecl.
func (*exportDecl) Kind() NodeKind { return KindExportDecl }

// Span returns the source span of the export declaration.
func (e *exportDecl) Span() Span { return e.nodeSpan }

func (e *exportDecl) Doc() CommentGroup { return e.doc }
func (e *exportDecl) Expr() Expr        { return e.expr }
func (e *exportDecl) As() Expr          { return e.as }
