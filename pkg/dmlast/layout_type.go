// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// LayoutType represents a `layout "endian" { Fields... }` type.
type LayoutType interface {
	CompositeType
	Endian() Expr
	layoutTypeNode()
}

type layoutType struct {
	endian   Expr
	fields   []FieldVar
	nodeSpan Span
}

func (*layoutType) node()           {}
func (*layoutType) typeNode()       {}
func (*layoutType) layoutTypeNode() {}

// Kind returns KindLayoutType.
func (*layoutType) Kind() NodeKind { return KindLayoutType }

// Span returns the source span of the layout type.
func (l *layoutType) Span() Span { return l.nodeSpan }

func (l *layoutType) Endian() Expr       { return l.endian }
func (l *layoutType) Fields() []FieldVar { return l.fields }
