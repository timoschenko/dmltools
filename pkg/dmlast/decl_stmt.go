// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// DeclStmt wraps a declaration (such as VarDecl) inside a statement block.
type DeclStmt interface {
	Stmt
	Decl() Decl
	declStmtNode()
}

type declStmt struct {
	decl     Decl
	nodeSpan Span
}

func (*declStmt) node()         {}
func (*declStmt) stmtNode()     {}
func (*declStmt) declStmtNode() {}

// Kind returns KindDeclStmt.
func (*declStmt) Kind() NodeKind { return KindDeclStmt }

// Span returns the source span of the declaration statement.
func (d *declStmt) Span() Span { return d.nodeSpan }

func (d *declStmt) Decl() Decl { return d.decl }
