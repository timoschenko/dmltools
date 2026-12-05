// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// AssignStmt represents an assignment `lhs = rhs;` or `(a, b) = rhs;`.
type AssignStmt struct {
	LHS      []Expr
	IsTuple  bool
	RHS      Expr
	NodeSpan Span
}

// Span returns the source span of the assignment statement.
func (a *AssignStmt) Span() Span { return a.NodeSpan }
func (*AssignStmt) stmtNode()    {}
