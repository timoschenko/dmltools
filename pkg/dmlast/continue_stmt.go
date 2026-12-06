// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ContinueStmt represents a `continue;` statement.
type ContinueStmt interface {
	Stmt
	continueStmtNode()
}

type continueStmt struct {
	nodeSpan Span
}

func (*continueStmt) node()             {}
func (*continueStmt) stmtNode()         {}
func (*continueStmt) continueStmtNode() {}

// Kind returns KindContinueStmt.
func (*continueStmt) Kind() NodeKind { return KindContinueStmt }

// Span returns the source span of the continue statement.
func (c *continueStmt) Span() Span { return c.nodeSpan }
