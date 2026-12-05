// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ErrorStmt represents a statement-level `error ["msg"];` directive.
type ErrorStmt struct {
	Message  Expr
	NodeSpan Span
}

// Span returns the source span of the error statement.
func (e *ErrorStmt) Span() Span { return e.NodeSpan }
func (*ErrorStmt) stmtNode()    {}
