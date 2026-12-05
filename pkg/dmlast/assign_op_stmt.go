// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// AssignOpStmt represents a compound assignment `lhs op= rhs;`.
type AssignOpStmt struct {
	LHS      Expr
	Op       TokenKind
	RHS      Expr
	NodeSpan Span
}

// Span returns the source span of the compound assignment statement.
func (a *AssignOpStmt) Span() Span { return a.NodeSpan }
func (*AssignOpStmt) stmtNode()    {}
