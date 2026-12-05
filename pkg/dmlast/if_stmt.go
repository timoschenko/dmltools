// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// IfStmt represents an `if` or `#if` statement.
type IfStmt struct {
	IsPreproc bool
	Cond      Expr
	Body      Stmt
	Else      Stmt
	NodeSpan  Span
}

// Span returns the source span of the if statement.
func (i *IfStmt) Span() Span { return i.NodeSpan }
func (*IfStmt) stmtNode()    {}
