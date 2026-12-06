// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// BasicLit represents a numeric, char, or string literal expression.
type BasicLit interface {
	Expr
	TokenNode
	TokenKind() TokenKind
	Value() string
	basicLitNode()
}

type basicLit struct {
	kind     TokenKind
	value    string
	tokIdx   int
	nodeSpan Span
}

func (*basicLit) node()         {}
func (*basicLit) exprNode()     {}
func (*basicLit) basicLitNode() {}

// Kind returns KindBasicLit.
func (*basicLit) Kind() NodeKind { return KindBasicLit }

// Span returns the source span of the literal.
func (b *basicLit) Span() Span { return b.nodeSpan }

func (b *basicLit) TokenKind() TokenKind { return b.kind }
func (b *basicLit) Value() string        { return b.value }
func (b *basicLit) TokIdx() int          { return b.tokIdx }
