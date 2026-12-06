// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Bitrange represents a bitrange specification `@ [msb:lsb]` or `@ [bit]`.
type Bitrange interface {
	Node
	MSB() Expr
	LSB() Expr
	bitrangeNode()
}

type bitrangeNode struct {
	msb      Expr
	lsb      Expr
	nodeSpan Span
}

func (*bitrangeNode) node()         {}
func (*bitrangeNode) bitrangeNode() {}

// Kind returns KindBitrange.
func (*bitrangeNode) Kind() NodeKind { return KindBitrange }

// Span returns the source span of the bitrange.
func (b *bitrangeNode) Span() Span { return b.nodeSpan }

func (b *bitrangeNode) MSB() Expr { return b.msb }
func (b *bitrangeNode) LSB() Expr { return b.lsb }
