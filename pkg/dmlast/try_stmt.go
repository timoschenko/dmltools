// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TryStmt represents a `try body catch handler` statement.
type TryStmt struct {
	Body     Stmt
	Catch    Stmt
	NodeSpan Span
}

// Span returns the source span of the try statement.
func (t *TryStmt) Span() Span { return t.NodeSpan }
func (*TryStmt) stmtNode()    {}
