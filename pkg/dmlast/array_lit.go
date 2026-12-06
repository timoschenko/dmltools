// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ArrayLit represents an array literal `[Elems...]`.
type ArrayLit interface {
	Expr
	Elems() []Expr
	arrayLitNode()
}

type arrayLit struct {
	elems    []Expr
	nodeSpan Span
}

func (*arrayLit) node()         {}
func (*arrayLit) exprNode()     {}
func (*arrayLit) arrayLitNode() {}

// Kind returns KindArrayLit.
func (*arrayLit) Kind() NodeKind { return KindArrayLit }

// Span returns the source span of the array literal.
func (a *arrayLit) Span() Span { return a.nodeSpan }

func (a *arrayLit) Elems() []Expr { return a.elems }
