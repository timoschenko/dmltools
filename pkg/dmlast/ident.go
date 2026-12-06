// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Ident represents an identifier in a DML declaration, type, or expression.
type Ident interface {
	Expr
	TokenNode
	Name() string
	IsPlaceholder() bool
	identNode()
}

type identNode struct {
	name     string
	nodeSpan Span
	tokIdx   int
}

func (*identNode) node()      {}
func (*identNode) exprNode()  {}
func (*identNode) identNode() {}

// Kind returns KindIdent.
func (*identNode) Kind() NodeKind { return KindIdent }

// Span returns the source span of the identifier.
func (id *identNode) Span() Span { return id.nodeSpan }

func (id *identNode) Name() string { return id.name }
func (id *identNode) TokIdx() int  { return id.tokIdx }

// IsPlaceholder reports whether id is the blank identifier "_".
func (id *identNode) IsPlaceholder() bool {
	return id.name == "_"
}
