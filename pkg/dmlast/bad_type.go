// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BadType represents an unparseable or unrecognized type expression.
type BadType interface {
	TypeExpr
	BadNode
	badTypeNode()
}

type badType struct {
	nodeSpan Span
}

func (*badType) node()        {}
func (*badType) typeNode()    {}
func (*badType) badNode()     {}
func (*badType) badTypeNode() {}

// Kind returns KindBadType.
func (*badType) Kind() NodeKind { return KindBadType }

// Span returns the source span of the bad type.
func (b *badType) Span() Span { return b.nodeSpan }
