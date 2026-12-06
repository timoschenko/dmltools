// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BadStmt represents an unparseable or unrecognized statement node.
type BadStmt interface {
	Stmt
	BadNode
	badStmtNode()
}

type badStmt struct {
	nodeSpan Span
}

func (*badStmt) node()        {}
func (*badStmt) stmtNode()    {}
func (*badStmt) badNode()     {}
func (*badStmt) badStmtNode() {}

// Kind returns KindBadStmt.
func (*badStmt) Kind() NodeKind { return KindBadStmt }

// Span returns the source span of the bad statement.
func (b *badStmt) Span() Span { return b.nodeSpan }
