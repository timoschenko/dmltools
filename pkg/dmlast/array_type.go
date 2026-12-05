// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ArrayType represents a fixed-size C array declarator `Elem[Len]`.
type ArrayType struct {
	Elem     TypeExpr
	Len      Expr
	LenText  string
	NodeSpan Span
}

// Span returns the source span of the array type.
func (a *ArrayType) Span() Span { return a.NodeSpan }
func (*ArrayType) typeNode()    {}
