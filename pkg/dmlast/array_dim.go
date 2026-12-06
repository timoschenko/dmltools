// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ArrayDim represents an array dimension `[ident < bound]` or `[ident < ...]`.
type ArrayDim interface {
	Node
	Index() Ident
	Bound() Expr
	IsEllipsis() bool
	arrayDimNode()
}

type arrayDim struct {
	index      Ident
	bound      Expr
	isEllipsis bool
	nodeSpan   Span
}

func (*arrayDim) node()         {}
func (*arrayDim) arrayDimNode() {}

// Kind returns KindArrayDim.
func (*arrayDim) Kind() NodeKind { return KindArrayDim }

// Span returns the source span of the array dimension.
func (a *arrayDim) Span() Span { return a.nodeSpan }

func (a *arrayDim) Index() Ident     { return a.index }
func (a *arrayDim) Bound() Expr      { return a.bound }
func (a *arrayDim) IsEllipsis() bool { return a.isEllipsis }
