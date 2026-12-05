// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ObjectDecl represents a DML object declaration (bank, register, field, etc.).
type ObjectDecl struct {
	Doc       *CommentGroup
	Kind      ObjectKind
	In        bool
	Name      *Ident
	Dims      []*ArrayDim
	Size      Expr
	Offset    Expr
	Bitrange  *Bitrange
	Templates []*Ident
	Desc      Expr
	Body      []Decl
	HasBody   bool
	NodeSpan  Span
}

// Span returns the source span of the object declaration.
func (o *ObjectDecl) Span() Span { return o.NodeSpan }
func (*ObjectDecl) declNode()    {}
