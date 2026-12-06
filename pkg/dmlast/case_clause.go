// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CaseClause represents a `case expr:` or `default:` clause in a switch.
type CaseClause interface {
	StmtContainer
	Value() Expr
	IsDefault() bool
	caseClauseNode()
}

type caseClause struct {
	value     Expr // nil for default
	isDefault bool
	stmts     []Stmt
	nodeSpan  Span
}

func (*caseClause) node()           {}
func (*caseClause) stmtNode()       {}
func (*caseClause) caseClauseNode() {}

// Kind returns KindCaseClause.
func (*caseClause) Kind() NodeKind { return KindCaseClause }

// Span returns the source span of the case clause.
func (c *caseClause) Span() Span { return c.nodeSpan }

func (c *caseClause) Value() Expr     { return c.value }
func (c *caseClause) IsDefault() bool { return c.isDefault }
func (c *caseClause) Stmts() []Stmt   { return c.stmts }
