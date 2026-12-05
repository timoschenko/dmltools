// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// DeleteStmt represents a `delete expr;` statement.
type DeleteStmt struct {
	X        Expr
	NodeSpan Span
}

// Span returns the source span of the delete statement.
func (d *DeleteStmt) Span() Span { return d.NodeSpan }
func (*DeleteStmt) stmtNode()    {}
