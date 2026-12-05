// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// GotoStmt represents a `goto label;` statement.
type GotoStmt struct {
	Label    *Ident
	NodeSpan Span
}

// Span returns the source span of the goto statement.
func (g *GotoStmt) Span() Span { return g.NodeSpan }
func (*GotoStmt) stmtNode()    {}
