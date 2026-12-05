// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ProvisionalDecl represents a `provisional ...;` header directive.
type ProvisionalDecl struct {
	Features []*Ident
	NodeSpan Span
}

// Span returns the source span of the provisional directive.
func (p *ProvisionalDecl) Span() Span { return p.NodeSpan }
func (*ProvisionalDecl) declNode()    {}
