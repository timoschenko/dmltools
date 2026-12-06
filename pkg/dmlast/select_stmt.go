// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// SelectStmt represents a `select` or `#select` statement.
type SelectStmt interface {
	IterStmt
	Where() Expr
	Else() Stmt
	selectStmtNode()
}

type selectStmt struct {
	isPreproc bool
	varIdent  Ident
	iter      Expr
	where     Expr
	body      Stmt
	elseStmt  Stmt
	scopeSpan Span
	nodeSpan  Span
}

func (*selectStmt) node()           {}
func (*selectStmt) stmtNode()       {}
func (*selectStmt) selectStmtNode() {}

// Kind returns KindSelectStmt.
func (*selectStmt) Kind() NodeKind { return KindSelectStmt }

// Span returns the source span of the select statement.
func (s *selectStmt) Span() Span { return s.nodeSpan }

func (s *selectStmt) IsPreproc() bool { return s.isPreproc }
func (s *selectStmt) Var() Ident      { return s.varIdent }
func (s *selectStmt) Iter() Expr      { return s.iter }
func (s *selectStmt) Where() Expr     { return s.where }
func (s *selectStmt) Body() Stmt      { return s.body }
func (s *selectStmt) Else() Stmt      { return s.elseStmt }
func (s *selectStmt) ScopeSpan() Span { return s.scopeSpan }
