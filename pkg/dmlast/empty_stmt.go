// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// EmptyStmt represents an empty `;` statement.
type EmptyStmt interface {
	Stmt
	emptyStmtNode()
}

type emptyStmt struct {
	nodeSpan Span
}

func (*emptyStmt) node()          {}
func (*emptyStmt) stmtNode()      {}
func (*emptyStmt) emptyStmtNode() {}

// Kind returns KindEmptyStmt.
func (*emptyStmt) Kind() NodeKind { return KindEmptyStmt }

// Span returns the source span of the empty statement.
func (e *emptyStmt) Span() Span { return e.nodeSpan }
