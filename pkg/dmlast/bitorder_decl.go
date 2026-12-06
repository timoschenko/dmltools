// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BitorderDecl represents a `bitorder be|le;` header directive.
type BitorderDecl interface {
	Decl
	Endian() string
	EndianSpan() Span
	EndianTokIdx() int
	bitorderDeclNode()
}

type bitorderDecl struct {
	endian       string
	endianSpan   Span
	endianTokIdx int
	nodeSpan     Span
}

func (*bitorderDecl) node()             {}
func (*bitorderDecl) declNode()         {}
func (*bitorderDecl) bitorderDeclNode() {}

// Kind returns KindBitorderDecl.
func (*bitorderDecl) Kind() NodeKind { return KindBitorderDecl }

// Span returns the source span of the bitorder directive.
func (b *bitorderDecl) Span() Span { return b.nodeSpan }

func (b *bitorderDecl) Endian() string   { return b.endian }
func (b *bitorderDecl) EndianSpan() Span { return b.endianSpan }
func (b *bitorderDecl) EndianTokIdx() int {
	return b.endianTokIdx
}
