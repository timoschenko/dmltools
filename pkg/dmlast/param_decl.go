// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ParamDecl represents a `param` declaration or definition.
type ParamDecl interface {
	Decl
	Documented
	Named
	Typed
	IsAuto() bool
	Op() ParamAssignOp
	Value() Expr
	IsDefinition() bool
	paramDeclNode()
}

type paramDecl struct {
	doc      CommentGroup
	name     Ident
	isAuto   bool
	typ      TypeExpr
	op       ParamAssignOp
	value    Expr
	nodeSpan Span
}

func (*paramDecl) node()          {}
func (*paramDecl) declNode()      {}
func (*paramDecl) paramDeclNode() {}

// Kind returns KindParamDecl.
func (*paramDecl) Kind() NodeKind { return KindParamDecl }

// Span returns the source span of the parameter declaration.
func (p *paramDecl) Span() Span { return p.nodeSpan }

func (p *paramDecl) Doc() CommentGroup { return p.doc }
func (p *paramDecl) Name() Ident       { return p.name }
func (p *paramDecl) IsAuto() bool      { return p.isAuto }
func (p *paramDecl) Type() TypeExpr    { return p.typ }
func (p *paramDecl) Op() ParamAssignOp { return p.op }
func (p *paramDecl) Value() Expr       { return p.value }

// IsDefinition reports whether the parameter supplies a value or default.
func (p *paramDecl) IsDefinition() bool {
	return p.op != ParamAssignNone
}
