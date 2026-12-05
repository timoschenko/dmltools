// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ForStmt represents a `for (init; cond; post) body` statement.
type ForStmt struct {
	Init     []Stmt // *DeclStmt, *AssignStmt, *AssignOpStmt, or *ExprStmt
	Cond     Expr
	Post     []Stmt
	Body     Stmt
	NodeSpan Span
}

// Span returns the source span of the for statement.
func (f *ForStmt) Span() Span { return f.NodeSpan }
func (*ForStmt) stmtNode()    {}
