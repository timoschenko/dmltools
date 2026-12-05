// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// NamedType represents a C/DML scalar or named type such as `int`, `uint32`,
// `unsigned`, `unsigned int`, `signed char`, or `my_type_t`.
type NamedType struct {
	Sign       string // "signed", "unsigned", or ""
	SignSpan   Span
	SignTokIdx int
	Name       *Ident // nil for bare `signed` or `unsigned`
	IsBuiltin  bool
	NodeSpan   Span
}

// Span returns the source span of the named type.
func (n *NamedType) Span() Span { return n.NodeSpan }
func (*NamedType) typeNode()    {}
