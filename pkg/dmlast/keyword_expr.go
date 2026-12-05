// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// KeywordExpr represents `this`, `default`, `template`, or `undefined` used
// as an expression atom.
type KeywordExpr struct {
	Kind     TokenKind
	TokIdx   int
	NodeSpan Span
}

// Span returns the source span of the keyword expression.
func (k *KeywordExpr) Span() Span { return k.NodeSpan }
func (*KeywordExpr) exprNode()    {}
