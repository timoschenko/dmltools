// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TupleLit represents a parenthesized tuple initializer `(a, b, ...)`.
type TupleLit interface {
	Expr
	Elems() []Expr
	tupleLitNode()
}

type tupleLit struct {
	elems    []Expr
	nodeSpan Span
}

func (*tupleLit) node()         {}
func (*tupleLit) exprNode()     {}
func (*tupleLit) tupleLitNode() {}

// Kind returns KindTupleLit.
func (*tupleLit) Kind() NodeKind { return KindTupleLit }

// Span returns the source span of the tuple literal.
func (t *tupleLit) Span() Span { return t.nodeSpan }

func (t *tupleLit) Elems() []Expr { return t.elems }
