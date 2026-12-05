// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// DeclStmt wraps a declaration (such as *VarDecl) inside a statement block.
type DeclStmt struct {
	Decl     Decl
	NodeSpan Span
}

// Span returns the source span of the declaration statement.
func (d *DeclStmt) Span() Span { return d.NodeSpan }
func (*DeclStmt) stmtNode()    {}
