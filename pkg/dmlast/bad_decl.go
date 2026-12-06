// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BadDecl represents an unparseable or unrecognized declaration node.
type BadDecl interface {
	Decl
	BadNode
	badDeclNode()
}

type badDecl struct {
	nodeSpan Span
}

func (*badDecl) node()        {}
func (*badDecl) declNode()    {}
func (*badDecl) badNode()     {}
func (*badDecl) badDeclNode() {}

// Kind returns KindBadDecl.
func (*badDecl) Kind() NodeKind { return KindBadDecl }

// Span returns the source span of the bad declaration.
func (b *badDecl) Span() Span { return b.nodeSpan }
