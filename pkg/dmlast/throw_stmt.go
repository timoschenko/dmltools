// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ThrowStmt represents a `throw;` statement.
type ThrowStmt interface {
	Stmt
	throwStmtNode()
}

type throwStmt struct {
	nodeSpan Span
}

func (*throwStmt) node()          {}
func (*throwStmt) stmtNode()      {}
func (*throwStmt) throwStmtNode() {}

// Kind returns KindThrowStmt.
func (*throwStmt) Kind() NodeKind { return KindThrowStmt }

// Span returns the source span of the throw statement.
func (t *throwStmt) Span() Span { return t.nodeSpan }
