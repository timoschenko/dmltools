// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// VectType represents a DML `vect` type modifier applied to Elem.
type VectType interface {
	WrappedType
	vectTypeNode()
}

type vectType struct {
	elem     TypeExpr
	nodeSpan Span
}

func (*vectType) node()         {}
func (*vectType) typeNode()     {}
func (*vectType) vectTypeNode() {}

// Kind returns KindVectType.
func (*vectType) Kind() NodeKind { return KindVectType }

// Span returns the source span of the vect type.
func (v *vectType) Span() Span { return v.nodeSpan }

func (v *vectType) Elem() TypeExpr { return v.elem }
