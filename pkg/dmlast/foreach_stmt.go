// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ForeachStmt represents a `foreach` or `#foreach` statement.
type ForeachStmt struct {
	IsPreproc bool
	Var       *Ident
	Iter      Expr
	Body      Stmt
	ScopeSpan Span
	NodeSpan  Span
}

// Span returns the source span of the foreach statement.
func (f *ForeachStmt) Span() Span { return f.NodeSpan }
func (*ForeachStmt) stmtNode()    {}
