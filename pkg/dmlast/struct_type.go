// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// StructType represents a `struct [Tag] [{ Fields... }]` type.
type StructType interface {
	TaggedType
	structTypeNode()
}

type structType struct {
	tag      Ident
	hasBody  bool
	fields   []FieldVar
	nodeSpan Span
}

func (*structType) node()           {}
func (*structType) typeNode()       {}
func (*structType) structTypeNode() {}

// Kind returns KindStructType.
func (*structType) Kind() NodeKind { return KindStructType }

// Span returns the source span of the struct type.
func (s *structType) Span() Span { return s.nodeSpan }

func (s *structType) Tag() Ident         { return s.tag }
func (s *structType) HasBody() bool      { return s.hasBody }
func (s *structType) Fields() []FieldVar { return s.fields }
