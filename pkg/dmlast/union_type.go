// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// UnionType represents a `union [Tag] [{ Fields... }]` type.
type UnionType interface {
	TaggedType
	unionTypeNode()
}

type unionType struct {
	tag      Ident
	hasBody  bool
	fields   []FieldVar
	nodeSpan Span
}

func (*unionType) node()          {}
func (*unionType) typeNode()      {}
func (*unionType) unionTypeNode() {}

// Kind returns KindUnionType.
func (*unionType) Kind() NodeKind { return KindUnionType }

// Span returns the source span of the union type.
func (u *unionType) Span() Span { return u.nodeSpan }

func (u *unionType) Tag() Ident         { return u.tag }
func (u *unionType) HasBody() bool      { return u.hasBody }
func (u *unionType) Fields() []FieldVar { return u.fields }
