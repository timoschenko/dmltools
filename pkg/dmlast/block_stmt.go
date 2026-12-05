// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BlockStmt represents a `{ ... }` block statement.
type BlockStmt struct {
	List     []Stmt
	NodeSpan Span
}

// Span returns the source span of the block statement.
func (b *BlockStmt) Span() Span { return b.NodeSpan }
func (*BlockStmt) stmtNode()    {}
