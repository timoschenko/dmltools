// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ParamVar represents an input or output parameter in a method signature.
type ParamVar interface {
	TypedBinding
	IsInline() bool
	paramVarNode()
}

type paramVar struct {
	name     Ident
	typ      TypeExpr
	isInline bool
	isConst  bool
	nodeSpan Span
}

func (*paramVar) node()         {}
func (*paramVar) paramVarNode() {}

// Kind returns KindParamVar.
func (*paramVar) Kind() NodeKind { return KindParamVar }

// Span returns the source span of the parameter.
func (p *paramVar) Span() Span { return p.nodeSpan }

func (p *paramVar) Name() Ident    { return p.name }
func (p *paramVar) Type() TypeExpr { return p.typ }
func (p *paramVar) IsInline() bool { return p.isInline }
func (p *paramVar) IsConst() bool  { return p.isConst }
