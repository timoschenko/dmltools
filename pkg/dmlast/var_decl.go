// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// VarDecl represents a `local`, `static`, `session`, or `saved` variable
// declaration (single or tuple).
type VarDecl struct {
	Doc      *CommentGroup
	Storage  StorageKind
	Vars     []*FieldVar
	Init     Expr
	NodeSpan Span
}

// Span returns the source span of the variable declaration.
func (v *VarDecl) Span() Span { return v.NodeSpan }
func (*VarDecl) declNode()    {}
