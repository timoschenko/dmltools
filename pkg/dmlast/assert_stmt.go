// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// AssertStmt represents an `assert cond;` statement.
type AssertStmt interface {
	Stmt
	Cond() Expr
	assertStmtNode()
}

type assertStmt struct {
	cond     Expr
	nodeSpan Span
}

func (*assertStmt) node()           {}
func (*assertStmt) stmtNode()       {}
func (*assertStmt) assertStmtNode() {}

// Kind returns KindAssertStmt.
func (*assertStmt) Kind() NodeKind { return KindAssertStmt }

// Span returns the source span of the assert statement.
func (a *assertStmt) Span() Span { return a.nodeSpan }

func (a *assertStmt) Cond() Expr { return a.cond }
