// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ExprStmt represents a standalone expression statement.
type ExprStmt interface {
	Stmt
	X() Expr
	exprStmtNode()
}

type exprStmt struct {
	x        Expr
	nodeSpan Span
}

func (*exprStmt) node()         {}
func (*exprStmt) stmtNode()     {}
func (*exprStmt) exprStmtNode() {}

// Kind returns KindExprStmt.
func (*exprStmt) Kind() NodeKind { return KindExprStmt }

// Span returns the source span of the expression statement.
func (e *exprStmt) Span() Span { return e.nodeSpan }

func (e *exprStmt) X() Expr { return e.x }
