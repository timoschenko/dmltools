// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ParamDecl represents a `param` declaration or definition.
type ParamDecl struct {
	Doc      *CommentGroup
	Name     *Ident
	IsAuto   bool
	Type     TypeExpr
	Op       ParamAssignOp
	Value    Expr
	NodeSpan Span
}

// Span returns the source span of the parameter declaration.
func (p *ParamDecl) Span() Span { return p.NodeSpan }
func (*ParamDecl) declNode()    {}

// IsDefinition reports whether the parameter supplies a value or default.
func (p *ParamDecl) IsDefinition() bool {
	return p != nil && p.Op != ParamAssignNone
}
