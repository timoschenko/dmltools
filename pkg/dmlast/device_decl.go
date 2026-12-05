// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// DeviceDecl represents a `device <name>;` header directive.
type DeviceDecl struct {
	Doc           *CommentGroup
	Name          *Ident
	KeywordSpan   Span
	KeywordTokIdx int
	NodeSpan      Span
}

// Span returns the source span of the device directive.
func (d *DeviceDecl) Span() Span { return d.NodeSpan }
func (*DeviceDecl) declNode()    {}
