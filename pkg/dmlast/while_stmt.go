// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// WhileStmt represents a `while (cond) body` statement.
type WhileStmt struct {
	Cond     Expr
	Body     Stmt
	NodeSpan Span
}

// Span returns the source span of the while statement.
func (w *WhileStmt) Span() Span { return w.NodeSpan }
func (*WhileStmt) stmtNode()    {}
