// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BreakStmt represents a `break;` statement.
type BreakStmt interface {
	Stmt
	breakStmtNode()
}

type breakStmt struct {
	nodeSpan Span
}

func (*breakStmt) node()          {}
func (*breakStmt) stmtNode()      {}
func (*breakStmt) breakStmtNode() {}

// Kind returns KindBreakStmt.
func (*breakStmt) Kind() NodeKind { return KindBreakStmt }

// Span returns the source span of the break statement.
func (b *breakStmt) Span() Span { return b.nodeSpan }
