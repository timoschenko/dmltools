// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// GotoStmt represents a `goto label;` statement.
type GotoStmt interface {
	Stmt
	Label() Ident
	gotoStmtNode()
}

type gotoStmt struct {
	label    Ident
	nodeSpan Span
}

func (*gotoStmt) node()         {}
func (*gotoStmt) stmtNode()     {}
func (*gotoStmt) gotoStmtNode() {}

// Kind returns KindGotoStmt.
func (*gotoStmt) Kind() NodeKind { return KindGotoStmt }

// Span returns the source span of the goto statement.
func (g *gotoStmt) Span() Span { return g.nodeSpan }

func (g *gotoStmt) Label() Ident { return g.label }
