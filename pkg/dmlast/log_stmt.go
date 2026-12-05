// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// LogStmt represents a `log ...: fmt, args...;` statement.
type LogStmt struct {
	KindText     string
	KindSpan     Span
	KindTokIdx   int
	KindIsIdent  bool
	KindIsString bool
	Level        Expr
	ThenLevel    Expr
	Group        Expr
	Format       Expr
	Args         []Expr
	NodeSpan     Span
}

// Span returns the source span of the log statement.
func (l *LogStmt) Span() Span { return l.NodeSpan }
func (*LogStmt) stmtNode()    {}
