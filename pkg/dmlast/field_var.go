// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// FieldVar represents a single C/DML typed declarator with extracted name and
// normalized type expression.
type FieldVar interface {
	TypedBinding
	BitWidth() Expr
	Bitrange() Bitrange
	IsFunc() bool
	fieldVarNode()
}

type fieldVar struct {
	name     Ident
	typ      TypeExpr
	bitWidth Expr
	bitrange Bitrange
	isConst  bool
	isFunc   bool
	nodeSpan Span
}

func (*fieldVar) node()         {}
func (*fieldVar) fieldVarNode() {}

// Kind returns KindFieldVar.
func (*fieldVar) Kind() NodeKind { return KindFieldVar }

// Span returns the source span of the declarator.
func (f *fieldVar) Span() Span { return f.nodeSpan }

func (f *fieldVar) Name() Ident        { return f.name }
func (f *fieldVar) Type() TypeExpr     { return f.typ }
func (f *fieldVar) BitWidth() Expr     { return f.bitWidth }
func (f *fieldVar) Bitrange() Bitrange { return f.bitrange }
func (f *fieldVar) IsConst() bool      { return f.isConst }
func (f *fieldVar) IsFunc() bool       { return f.isFunc }
