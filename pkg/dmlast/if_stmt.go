// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// IfStmt represents an `if` or `#if` statement.
type IfStmt interface {
	Stmt
	IsPreproc() bool
	Cond() Expr
	Body() Stmt
	Else() Stmt
	ifStmtNode()
}

type ifStmt struct {
	isPreproc bool
	cond      Expr
	body      Stmt
	elseStmt  Stmt
	nodeSpan  Span
}

func (*ifStmt) node()       {}
func (*ifStmt) stmtNode()   {}
func (*ifStmt) ifStmtNode() {}

// Kind returns KindIfStmt.
func (*ifStmt) Kind() NodeKind { return KindIfStmt }

// Span returns the source span of the if statement.
func (i *ifStmt) Span() Span { return i.nodeSpan }

func (i *ifStmt) IsPreproc() bool { return i.isPreproc }
func (i *ifStmt) Cond() Expr      { return i.cond }
func (i *ifStmt) Body() Stmt      { return i.body }
func (i *ifStmt) Else() Stmt      { return i.elseStmt }
