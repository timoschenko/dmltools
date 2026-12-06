// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ArrayType represents a fixed-size C array declarator `Elem[Len]`.
type ArrayType interface {
	WrappedType
	Len() Expr
	LenText() string
	arrayTypeNode()
}

type arrayType struct {
	elem     TypeExpr
	length   Expr
	lenText  string
	nodeSpan Span
}

func (*arrayType) node()          {}
func (*arrayType) typeNode()      {}
func (*arrayType) arrayTypeNode() {}

// Kind returns KindArrayType.
func (*arrayType) Kind() NodeKind { return KindArrayType }

// Span returns the source span of the array type.
func (a *arrayType) Span() Span { return a.nodeSpan }

func (a *arrayType) Elem() TypeExpr  { return a.elem }
func (a *arrayType) Len() Expr       { return a.length }
func (a *arrayType) LenText() string { return a.lenText }
