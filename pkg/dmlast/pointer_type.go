// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// PointerType represents a pointer type `*Elem`.
type PointerType interface {
	WrappedType
	pointerTypeNode()
}

type pointerType struct {
	elem     TypeExpr
	nodeSpan Span
}

func (*pointerType) node()            {}
func (*pointerType) typeNode()        {}
func (*pointerType) pointerTypeNode() {}

// Kind returns KindPointerType.
func (*pointerType) Kind() NodeKind { return KindPointerType }

// Span returns the source span of the pointer type.
func (p *pointerType) Span() Span { return p.nodeSpan }

func (p *pointerType) Elem() TypeExpr { return p.elem }
