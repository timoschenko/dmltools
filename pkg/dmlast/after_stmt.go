// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// AfterStmt represents an `after ...: call;` statement.
type AfterStmt struct {
	Delay      Expr
	Unit       string
	UnitSpan   Span
	UnitTokIdx int
	HasArrow   bool
	ArrowSpan  Span
	HookArgs   []*Ident
	Call       Expr
	ScopeSpan  Span
	NodeSpan   Span
}

// Span returns the source span of the after statement.
func (a *AfterStmt) Span() Span { return a.NodeSpan }
func (*AfterStmt) stmtNode()    {}
