// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// FuncType represents a C function declarator `(Params..., ...) -> Elem`.
type FuncType interface {
	WrappedType
	FieldParamList
	IsVariadic() bool
	funcTypeNode()
}

type funcType struct {
	elem     TypeExpr
	params   []FieldVar
	variadic bool
	nodeSpan Span
}

func (*funcType) node()         {}
func (*funcType) typeNode()     {}
func (*funcType) funcTypeNode() {}

// Kind returns KindFuncType.
func (*funcType) Kind() NodeKind { return KindFuncType }

// Span returns the source span of the function type.
func (f *funcType) Span() Span { return f.nodeSpan }

func (f *funcType) Elem() TypeExpr     { return f.elem }
func (f *funcType) Params() []FieldVar { return f.params }
func (f *funcType) IsVariadic() bool   { return f.variadic }
