// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// QualifiedType represents a `const` qualifier applied to Elem.
type QualifiedType struct {
	Const    bool
	Elem     TypeExpr
	NodeSpan Span
}

// Span returns the source span of the qualified type.
func (q *QualifiedType) Span() Span { return q.NodeSpan }
func (*QualifiedType) typeNode()    {}
