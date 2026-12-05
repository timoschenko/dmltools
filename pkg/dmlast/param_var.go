// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ParamVar represents an input or output parameter in a method signature.
type ParamVar struct {
	Name     *Ident
	Type     TypeExpr
	IsInline bool
	IsConst  bool
	NodeSpan Span
}

// Span returns the source span of the parameter.
func (p *ParamVar) Span() Span { return p.NodeSpan }
