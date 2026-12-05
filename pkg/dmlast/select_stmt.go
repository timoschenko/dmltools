// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// SelectStmt represents a `select` or `#select` statement.
type SelectStmt struct {
	IsPreproc bool
	Var       *Ident
	Iter      Expr
	Where     Expr
	Body      Stmt
	Else      Stmt
	ScopeSpan Span
	NodeSpan  Span
}

// Span returns the source span of the select statement.
func (s *SelectStmt) Span() Span { return s.NodeSpan }
func (*SelectStmt) stmtNode()    {}
