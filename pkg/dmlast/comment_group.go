// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import "strings"

// CommentGroup represents a sequence of comments with no other tokens and no
// empty lines between them.
type CommentGroup interface {
	Node
	List() []Comment
	Text() string
	commentGroupNode()
}

type commentGroup struct {
	list []Comment
}

func (*commentGroup) node()             {}
func (*commentGroup) commentGroupNode() {}

// Kind returns KindCommentGroup.
func (*commentGroup) Kind() NodeKind { return KindCommentGroup }

// Span returns the source span covering all comments in the group.
func (g *commentGroup) Span() Span {
	if len(g.list) == 0 {
		return InvalidSpan
	}
	return Span{
		start: g.list[0].Span().Start(),
		end:   g.list[len(g.list)-1].Span().End(),
	}
}

func (g *commentGroup) List() []Comment { return g.list }

// Text returns the concatenated comment texts joined by newlines.
func (g *commentGroup) Text() string {
	if len(g.list) == 0 {
		return ""
	}
	parts := make([]string, len(g.list))
	for i, c := range g.list {
		parts[i] = c.Text()
	}
	return strings.Join(parts, "\n")
}
