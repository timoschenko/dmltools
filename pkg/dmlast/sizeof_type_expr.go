// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// SizeofTypeExpr represents `sizeoftype(Type)` or `sizeoftype Type`.
type SizeofTypeExpr struct {
	Type     TypeExpr
	Paren    bool
	NodeSpan Span
}

// Span returns the source span of the sizeoftype expression.
func (s *SizeofTypeExpr) Span() Span { return s.NodeSpan }
func (*SizeofTypeExpr) exprNode()    {}
