// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// DoWhileStmt represents a `do body while (cond);` statement.
type DoWhileStmt struct {
	Body     Stmt
	Cond     Expr
	NodeSpan Span
}

// Span returns the source span of the do-while statement.
func (d *DoWhileStmt) Span() Span { return d.NodeSpan }
func (*DoWhileStmt) stmtNode()    {}
