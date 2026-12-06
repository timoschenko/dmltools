// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// SequenceType represents a `sequence(Template)` type.
type SequenceType interface {
	TypeExpr
	TemplateRef
	sequenceTypeNode()
}

type sequenceType struct {
	template Ident
	nodeSpan Span
}

func (*sequenceType) node()             {}
func (*sequenceType) typeNode()         {}
func (*sequenceType) sequenceTypeNode() {}

// Kind returns KindSequenceType.
func (*sequenceType) Kind() NodeKind { return KindSequenceType }

// Span returns the source span of the sequence type.
func (s *sequenceType) Span() Span { return s.nodeSpan }

func (s *sequenceType) Template() Ident { return s.template }
