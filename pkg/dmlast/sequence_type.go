// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// SequenceType represents a `sequence(Template)` type.
type SequenceType struct {
	Template *Ident
	NodeSpan Span
}

// Span returns the source span of the sequence type.
func (s *SequenceType) Span() Span { return s.NodeSpan }
func (*SequenceType) typeNode()    {}
