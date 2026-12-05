// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BitorderDecl represents a `bitorder be|le;` header directive.
type BitorderDecl struct {
	Endian       string
	EndianSpan   Span
	EndianTokIdx int
	NodeSpan     Span
}

// Span returns the source span of the bitorder directive.
func (b *BitorderDecl) Span() Span { return b.NodeSpan }
func (*BitorderDecl) declNode()    {}
