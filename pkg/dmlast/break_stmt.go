// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BreakStmt represents a `break;` statement.
type BreakStmt struct {
	NodeSpan Span
}

// Span returns the source span of the break statement.
func (b *BreakStmt) Span() Span { return b.NodeSpan }
func (*BreakStmt) stmtNode()    {}
