// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// AssertStmt represents an `assert cond;` statement.
type AssertStmt struct {
	Cond     Expr
	NodeSpan Span
}

// Span returns the source span of the assert statement.
func (a *AssertStmt) Span() Span { return a.NodeSpan }
func (*AssertStmt) stmtNode()    {}
