// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// DeleteStmt represents a `delete expr;` statement.
type DeleteStmt interface {
	Stmt
	X() Expr
	deleteStmtNode()
}

type deleteStmt struct {
	x        Expr
	nodeSpan Span
}

func (*deleteStmt) node()           {}
func (*deleteStmt) stmtNode()       {}
func (*deleteStmt) deleteStmtNode() {}

// Kind returns KindDeleteStmt.
func (*deleteStmt) Kind() NodeKind { return KindDeleteStmt }

// Span returns the source span of the delete statement.
func (d *deleteStmt) Span() Span { return d.nodeSpan }

func (d *deleteStmt) X() Expr { return d.x }
