// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ForeachStmt represents a `foreach` or `#foreach` statement.
type ForeachStmt interface {
	IterStmt
	foreachStmtNode()
}

type foreachStmt struct {
	isPreproc bool
	varIdent  Ident
	iter      Expr
	body      Stmt
	scopeSpan Span
	nodeSpan  Span
}

func (*foreachStmt) node()            {}
func (*foreachStmt) stmtNode()        {}
func (*foreachStmt) foreachStmtNode() {}

// Kind returns KindForeachStmt.
func (*foreachStmt) Kind() NodeKind { return KindForeachStmt }

// Span returns the source span of the foreach statement.
func (f *foreachStmt) Span() Span { return f.nodeSpan }

func (f *foreachStmt) IsPreproc() bool { return f.isPreproc }
func (f *foreachStmt) Var() Ident      { return f.varIdent }
func (f *foreachStmt) Iter() Expr      { return f.iter }
func (f *foreachStmt) Body() Stmt      { return f.body }
func (f *foreachStmt) ScopeSpan() Span { return f.scopeSpan }
