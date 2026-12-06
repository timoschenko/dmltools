// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TryStmt represents a `try body catch handler` statement.
type TryStmt interface {
	Stmt
	Body() Stmt
	Catch() Stmt
	tryStmtNode()
}

type tryStmt struct {
	body     Stmt
	catch    Stmt
	nodeSpan Span
}

func (*tryStmt) node()        {}
func (*tryStmt) stmtNode()    {}
func (*tryStmt) tryStmtNode() {}

// Kind returns KindTryStmt.
func (*tryStmt) Kind() NodeKind { return KindTryStmt }

// Span returns the source span of the try statement.
func (t *tryStmt) Span() Span { return t.nodeSpan }

func (t *tryStmt) Body() Stmt  { return t.body }
func (t *tryStmt) Catch() Stmt { return t.catch }
