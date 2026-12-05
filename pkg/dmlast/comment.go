// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Comment represents a single line or block comment.
type Comment struct {
	Text     string
	NodeSpan Span
	TokIdx   int
}

// Span returns the source span of the comment.
func (c *Comment) Span() Span { return c.NodeSpan }
