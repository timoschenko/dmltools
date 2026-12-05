// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// LogGroupDecl represents a `loggroup <ident>;` declaration.
type LogGroupDecl struct {
	Doc      *CommentGroup
	Name     *Ident
	NodeSpan Span
}

// Span returns the source span of the loggroup declaration.
func (l *LogGroupDecl) Span() Span { return l.NodeSpan }
func (*LogGroupDecl) declNode()    {}
