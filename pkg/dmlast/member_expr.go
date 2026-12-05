// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// MemberExpr represents `X.Member` or `X->Member` (including `.this`,
// `.default`, `.template`).
type MemberExpr struct {
	X             Expr
	Arrow         bool
	Member        *Ident
	MemberKeyword TokenKind
	MemberTokIdx  int
	NodeSpan      Span
}

// Span returns the source span of the member access expression.
func (m *MemberExpr) Span() Span { return m.NodeSpan }
func (*MemberExpr) exprNode()    {}
