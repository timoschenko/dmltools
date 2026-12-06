// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// WarningStmt represents a `warning "msg";` statement.
type WarningStmt interface {
	Stmt
	Message() Expr
	warningStmtNode()
}

type warningStmt struct {
	message  Expr
	nodeSpan Span
}

func (*warningStmt) node()            {}
func (*warningStmt) stmtNode()        {}
func (*warningStmt) warningStmtNode() {}

// Kind returns KindWarningStmt.
func (*warningStmt) Kind() NodeKind { return KindWarningStmt }

// Span returns the source span of the warning statement.
func (w *warningStmt) Span() Span { return w.nodeSpan }

func (w *warningStmt) Message() Expr { return w.message }
