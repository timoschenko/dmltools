// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// WarningStmt represents a `warning "msg";` statement.
type WarningStmt struct {
	Message  Expr
	NodeSpan Span
}

// Span returns the source span of the warning statement.
func (w *WarningStmt) Span() Span { return w.NodeSpan }
func (*WarningStmt) stmtNode()    {}
