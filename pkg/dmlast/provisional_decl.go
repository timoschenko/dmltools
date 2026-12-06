// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ProvisionalDecl represents a `provisional ...;` header directive.
type ProvisionalDecl interface {
	Decl
	Features() []Ident
	provisionalDeclNode()
}

type provisionalDecl struct {
	features []Ident
	nodeSpan Span
}

func (*provisionalDecl) node()                {}
func (*provisionalDecl) declNode()            {}
func (*provisionalDecl) provisionalDeclNode() {}

// Kind returns KindProvisionalDecl.
func (*provisionalDecl) Kind() NodeKind { return KindProvisionalDecl }

// Span returns the source span of the provisional directive.
func (p *provisionalDecl) Span() Span { return p.nodeSpan }

func (p *provisionalDecl) Features() []Ident { return p.features }
