// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Comment represents a single line or block comment.
type Comment interface {
	TokenNode
	Text() string
	commentNode()
}

type commentNode struct {
	text     string
	nodeSpan Span
	tokIdx   int
}

func (*commentNode) node()        {}
func (*commentNode) commentNode() {}

// Kind returns KindComment.
func (*commentNode) Kind() NodeKind { return KindComment }

// Span returns the source span of the comment.
func (c *commentNode) Span() Span { return c.nodeSpan }

func (c *commentNode) Text() string { return c.text }
func (c *commentNode) TokIdx() int  { return c.tokIdx }
