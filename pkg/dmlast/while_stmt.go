// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// WhileStmt represents a `while (cond) body` statement.
type WhileStmt interface {
	Stmt
	Cond() Expr
	Body() Stmt
	whileStmtNode()
}

type whileStmt struct {
	cond     Expr
	body     Stmt
	nodeSpan Span
}

func (*whileStmt) node()          {}
func (*whileStmt) stmtNode()      {}
func (*whileStmt) whileStmtNode() {}

// Kind returns KindWhileStmt.
func (*whileStmt) Kind() NodeKind { return KindWhileStmt }

// Span returns the source span of the while statement.
func (w *whileStmt) Span() Span { return w.nodeSpan }

func (w *whileStmt) Cond() Expr { return w.cond }
func (w *whileStmt) Body() Stmt { return w.body }
