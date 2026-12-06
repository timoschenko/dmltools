// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// MemberExpr represents `X.Member` or `X->Member` (including `.this`,
// `.default`, `.template`).
type MemberExpr interface {
	Expr
	X() Expr
	IsArrow() bool
	Member() Ident
	MemberKeyword() TokenKind
	MemberTokIdx() int
	memberExprNode()
}

type memberExpr struct {
	x             Expr
	arrow         bool
	member        Ident
	memberKeyword TokenKind
	memberTokIdx  int
	nodeSpan      Span
}

func (*memberExpr) node()           {}
func (*memberExpr) exprNode()       {}
func (*memberExpr) memberExprNode() {}

// Kind returns KindMemberExpr.
func (*memberExpr) Kind() NodeKind { return KindMemberExpr }

// Span returns the source span of the member access expression.
func (m *memberExpr) Span() Span { return m.nodeSpan }

func (m *memberExpr) X() Expr                  { return m.x }
func (m *memberExpr) IsArrow() bool            { return m.arrow }
func (m *memberExpr) Member() Ident            { return m.member }
func (m *memberExpr) MemberKeyword() TokenKind { return m.memberKeyword }
func (m *memberExpr) MemberTokIdx() int        { return m.memberTokIdx }
