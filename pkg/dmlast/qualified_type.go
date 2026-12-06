// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// QualifiedType represents a `const` qualifier applied to Elem.
type QualifiedType interface {
	WrappedType
	IsConst() bool
	qualifiedTypeNode()
}

type qualifiedType struct {
	isConst  bool
	elem     TypeExpr
	nodeSpan Span
}

func (*qualifiedType) node()              {}
func (*qualifiedType) typeNode()          {}
func (*qualifiedType) qualifiedTypeNode() {}

// Kind returns KindQualifiedType.
func (*qualifiedType) Kind() NodeKind { return KindQualifiedType }

// Span returns the source span of the qualified type.
func (q *qualifiedType) Span() Span { return q.nodeSpan }

func (q *qualifiedType) IsConst() bool  { return q.isConst }
func (q *qualifiedType) Elem() TypeExpr { return q.elem }
