// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import "strings"

// CommentGroup represents a sequence of comments with no other tokens and no
// empty lines between them.
type CommentGroup struct {
	List []*Comment
}

// Span returns the source span covering all comments in the group.
func (g *CommentGroup) Span() Span {
	if g == nil || len(g.List) == 0 {
		return InvalidSpan
	}
	return Span{
		Start: g.List[0].NodeSpan.Start,
		End:   g.List[len(g.List)-1].NodeSpan.End,
	}
}

// Text returns the concatenated comment texts joined by newlines.
func (g *CommentGroup) Text() string {
	if g == nil || len(g.List) == 0 {
		return ""
	}
	parts := make([]string, len(g.List))
	for i, c := range g.List {
		parts[i] = c.Text
	}
	return strings.Join(parts, "\n")
}
