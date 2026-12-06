// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// SwitchStmt represents a `switch (cond) { ... }` statement.
type SwitchStmt interface {
	StmtContainer
	Cond() Expr
	switchStmtNode()
}

type switchStmt struct {
	cond     Expr
	stmts    []Stmt // CaseClause or IfStmt (for #if in switch body)
	nodeSpan Span
}

func (*switchStmt) node()           {}
func (*switchStmt) stmtNode()       {}
func (*switchStmt) switchStmtNode() {}

// Kind returns KindSwitchStmt.
func (*switchStmt) Kind() NodeKind { return KindSwitchStmt }

// Span returns the source span of the switch statement.
func (s *switchStmt) Span() Span { return s.nodeSpan }

func (s *switchStmt) Cond() Expr    { return s.cond }
func (s *switchStmt) Stmts() []Stmt { return s.stmts }
