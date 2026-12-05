// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Ident represents an identifier in a DML declaration, type, or expression.
type Ident struct {
	Name     string
	NodeSpan Span
	TokIdx   int
}

// Span returns the source span of the identifier.
func (id *Ident) Span() Span { return id.NodeSpan }
func (*Ident) exprNode()     {}

// IsPlaceholder reports whether id is the blank identifier "_".
func (id *Ident) IsPlaceholder() bool {
	return id != nil && id.Name == "_"
}
