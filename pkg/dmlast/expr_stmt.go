// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ExprStmt represents a standalone expression statement.
type ExprStmt struct {
	X        Expr
	NodeSpan Span
}

// Span returns the source span of the expression statement.
func (e *ExprStmt) Span() Span { return e.NodeSpan }
func (*ExprStmt) stmtNode()    {}
