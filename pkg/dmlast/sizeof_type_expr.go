// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// SizeofTypeExpr represents `sizeoftype(Type)` or `sizeoftype Type`.
type SizeofTypeExpr interface {
	Expr
	Typed
	HasParen() bool
	sizeofTypeExprNode()
}

type sizeofTypeExpr struct {
	typ      TypeExpr
	paren    bool
	nodeSpan Span
}

func (*sizeofTypeExpr) node()               {}
func (*sizeofTypeExpr) exprNode()           {}
func (*sizeofTypeExpr) sizeofTypeExprNode() {}

// Kind returns KindSizeofTypeExpr.
func (*sizeofTypeExpr) Kind() NodeKind { return KindSizeofTypeExpr }

// Span returns the source span of the sizeoftype expression.
func (s *sizeofTypeExpr) Span() Span { return s.nodeSpan }

func (s *sizeofTypeExpr) Type() TypeExpr { return s.typ }
func (s *sizeofTypeExpr) HasParen() bool { return s.paren }
