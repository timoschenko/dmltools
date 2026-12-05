// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// EmptyStmt represents an empty `;` statement.
type EmptyStmt struct {
	NodeSpan Span
}

// Span returns the source span of the empty statement.
func (e *EmptyStmt) Span() Span { return e.NodeSpan }
func (*EmptyStmt) stmtNode()    {}
