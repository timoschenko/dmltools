// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ReturnStmt represents a `return [expr];` statement.
type ReturnStmt struct {
	Result   Expr
	NodeSpan Span
}

// Span returns the source span of the return statement.
func (r *ReturnStmt) Span() Span { return r.NodeSpan }
func (*ReturnStmt) stmtNode()    {}
