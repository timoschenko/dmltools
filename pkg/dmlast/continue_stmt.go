// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ContinueStmt represents a `continue;` statement.
type ContinueStmt struct {
	NodeSpan Span
}

// Span returns the source span of the continue statement.
func (c *ContinueStmt) Span() Span { return c.NodeSpan }
func (*ContinueStmt) stmtNode()    {}
