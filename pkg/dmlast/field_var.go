// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// FieldVar represents a single C/DML typed declarator with extracted name and
// normalized type expression.
type FieldVar struct {
	Name     *Ident
	Type     TypeExpr
	BitWidth Expr
	Bitrange *Bitrange
	IsConst  bool
	IsFunc   bool
	NodeSpan Span
}

// Span returns the source span of the declarator.
func (f *FieldVar) Span() Span { return f.NodeSpan }
