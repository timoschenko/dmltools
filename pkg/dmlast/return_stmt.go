// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ReturnStmt represents a `return [expr];` statement.
type ReturnStmt interface {
	Stmt
	Result() Expr
	returnStmtNode()
}

type returnStmt struct {
	result   Expr
	nodeSpan Span
}

func (*returnStmt) node()           {}
func (*returnStmt) stmtNode()       {}
func (*returnStmt) returnStmtNode() {}

// Kind returns KindReturnStmt.
func (*returnStmt) Kind() NodeKind { return KindReturnStmt }

// Span returns the source span of the return statement.
func (r *returnStmt) Span() Span { return r.nodeSpan }

func (r *returnStmt) Result() Expr { return r.result }
