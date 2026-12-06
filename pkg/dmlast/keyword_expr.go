// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// KeywordExpr represents `this`, `default`, `template`, or `undefined` used
// as an expression atom.
type KeywordExpr interface {
	Expr
	TokenNode
	TokenKind() TokenKind
	keywordExprNode()
}

type keywordExpr struct {
	kind     TokenKind
	tokIdx   int
	nodeSpan Span
}

func (*keywordExpr) node()            {}
func (*keywordExpr) exprNode()        {}
func (*keywordExpr) keywordExprNode() {}

// Kind returns KindKeywordExpr.
func (*keywordExpr) Kind() NodeKind { return KindKeywordExpr }

// Span returns the source span of the keyword expression.
func (k *keywordExpr) Span() Span { return k.nodeSpan }

func (k *keywordExpr) TokenKind() TokenKind { return k.kind }
func (k *keywordExpr) TokIdx() int          { return k.tokIdx }
