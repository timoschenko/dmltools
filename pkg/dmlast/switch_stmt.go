// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// SwitchStmt represents a `switch (cond) { ... }` statement.
type SwitchStmt struct {
	Cond     Expr
	Body     []Stmt // *CaseClause or *IfStmt (for #if in switch body)
	NodeSpan Span
}

// Span returns the source span of the switch statement.
func (s *SwitchStmt) Span() Span { return s.NodeSpan }
func (*SwitchStmt) stmtNode()    {}
