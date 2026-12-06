// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ErrorStmt represents a statement-level `error ["msg"];` directive.
type ErrorStmt interface {
	Stmt
	Message() Expr
	errorStmtNode()
}

type errorStmt struct {
	message  Expr
	nodeSpan Span
}

func (*errorStmt) node()          {}
func (*errorStmt) stmtNode()      {}
func (*errorStmt) errorStmtNode() {}

// Kind returns KindErrorStmt.
func (*errorStmt) Kind() NodeKind { return KindErrorStmt }

// Span returns the source span of the error statement.
func (e *errorStmt) Span() Span { return e.nodeSpan }

func (e *errorStmt) Message() Expr { return e.message }
