// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// AssignOpStmt represents a compound assignment `lhs op= rhs;`.
type AssignOpStmt interface {
	Stmt
	LHS() Expr
	Op() TokenKind
	RHS() Expr
	assignOpStmtNode()
}

type assignOpStmt struct {
	lhs      Expr
	op       TokenKind
	rhs      Expr
	nodeSpan Span
}

func (*assignOpStmt) node()             {}
func (*assignOpStmt) stmtNode()         {}
func (*assignOpStmt) assignOpStmtNode() {}

// Kind returns KindAssignOpStmt.
func (*assignOpStmt) Kind() NodeKind { return KindAssignOpStmt }

// Span returns the source span of the compound assignment statement.
func (a *assignOpStmt) Span() Span { return a.nodeSpan }

func (a *assignOpStmt) LHS() Expr     { return a.lhs }
func (a *assignOpStmt) Op() TokenKind { return a.op }
func (a *assignOpStmt) RHS() Expr     { return a.rhs }
