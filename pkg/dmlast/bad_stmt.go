// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BadStmt represents an unparseable or unrecognized statement node.
type BadStmt struct {
	NodeSpan Span
}

// Span returns the source span of the bad statement.
func (b *BadStmt) Span() Span { return b.NodeSpan }
func (*BadStmt) stmtNode()    {}
