// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BlockStmt represents a `{ ... }` block statement.
type BlockStmt interface {
	StmtContainer
	blockStmtNode()
}

type blockStmt struct {
	stmts    []Stmt
	nodeSpan Span
}

func (*blockStmt) node()          {}
func (*blockStmt) stmtNode()      {}
func (*blockStmt) blockStmtNode() {}

// Kind returns KindBlockStmt.
func (*blockStmt) Kind() NodeKind { return KindBlockStmt }

// Span returns the source span of the block statement.
func (b *blockStmt) Span() Span { return b.nodeSpan }

func (b *blockStmt) Stmts() []Stmt { return b.stmts }
