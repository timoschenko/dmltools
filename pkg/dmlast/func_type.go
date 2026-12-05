// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// FuncType represents a C function declarator `(Params..., ...) -> Elem`.
type FuncType struct {
	Elem     TypeExpr
	Params   []*FieldVar
	Variadic bool
	NodeSpan Span
}

// Span returns the source span of the function type.
func (f *FuncType) Span() Span { return f.NodeSpan }
func (*FuncType) typeNode()    {}
