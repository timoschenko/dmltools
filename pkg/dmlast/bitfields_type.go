// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BitfieldsType represents a `bitfields N { Fields... }` type.
type BitfieldsType interface {
	CompositeType
	Width() Expr
	bitfieldsTypeNode()
}

type bitfieldsType struct {
	width    Expr
	fields   []FieldVar
	nodeSpan Span
}

func (*bitfieldsType) node()              {}
func (*bitfieldsType) typeNode()          {}
func (*bitfieldsType) bitfieldsTypeNode() {}

// Kind returns KindBitfieldsType.
func (*bitfieldsType) Kind() NodeKind { return KindBitfieldsType }

// Span returns the source span of the bitfields type.
func (b *bitfieldsType) Span() Span { return b.nodeSpan }

func (b *bitfieldsType) Width() Expr        { return b.width }
func (b *bitfieldsType) Fields() []FieldVar { return b.fields }
