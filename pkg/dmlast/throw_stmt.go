// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ThrowStmt represents a `throw;` statement.
type ThrowStmt struct {
	NodeSpan Span
}

// Span returns the source span of the throw statement.
func (t *ThrowStmt) Span() Span { return t.NodeSpan }
func (*ThrowStmt) stmtNode()    {}
