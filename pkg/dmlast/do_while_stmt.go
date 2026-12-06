// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// DoWhileStmt represents a `do body while (cond);` statement.
type DoWhileStmt interface {
	Stmt
	Body() Stmt
	Cond() Expr
	doWhileStmtNode()
}

type doWhileStmt struct {
	body     Stmt
	cond     Expr
	nodeSpan Span
}

func (*doWhileStmt) node()            {}
func (*doWhileStmt) stmtNode()        {}
func (*doWhileStmt) doWhileStmtNode() {}

// Kind returns KindDoWhileStmt.
func (*doWhileStmt) Kind() NodeKind { return KindDoWhileStmt }

// Span returns the source span of the do-while statement.
func (d *doWhileStmt) Span() Span { return d.nodeSpan }

func (d *doWhileStmt) Body() Stmt { return d.body }
func (d *doWhileStmt) Cond() Expr { return d.cond }
