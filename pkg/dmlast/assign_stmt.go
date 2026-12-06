// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// AssignStmt represents an assignment `lhs = rhs;` or `(a, b) = rhs;`.
type AssignStmt interface {
	Stmt
	LHS() []Expr
	IsTuple() bool
	RHS() Expr
	assignStmtNode()
}

type assignStmt struct {
	lhs      []Expr
	isTuple  bool
	rhs      Expr
	nodeSpan Span
}

func (*assignStmt) node()           {}
func (*assignStmt) stmtNode()       {}
func (*assignStmt) assignStmtNode() {}

// Kind returns KindAssignStmt.
func (*assignStmt) Kind() NodeKind { return KindAssignStmt }

// Span returns the source span of the assignment statement.
func (a *assignStmt) Span() Span { return a.nodeSpan }

func (a *assignStmt) LHS() []Expr   { return a.lhs }
func (a *assignStmt) IsTuple() bool { return a.isTuple }
func (a *assignStmt) RHS() Expr     { return a.rhs }
