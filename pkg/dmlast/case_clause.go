// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CaseClause represents a `case expr:` or `default:` clause in a switch.
type CaseClause struct {
	Value     Expr // nil for default
	IsDefault bool
	Body      []Stmt
	NodeSpan  Span
}

// Span returns the source span of the case clause.
func (c *CaseClause) Span() Span { return c.NodeSpan }
func (*CaseClause) stmtNode()    {}
