// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// NamedType represents a C/DML scalar or named type such as `int`, `uint32`,
// `unsigned`, `unsigned int`, `signed char`, or `my_type_t`.
type NamedType interface {
	TypeExpr
	Named
	Sign() string
	SignSpan() Span
	SignTokIdx() int
	IsBuiltin() bool
	namedTypeNode()
}

type namedType struct {
	sign       string // "signed", "unsigned", or ""
	signSpan   Span
	signTokIdx int
	name       Ident // nil for bare `signed` or `unsigned`
	isBuiltin  bool
	nodeSpan   Span
}

func (*namedType) node()          {}
func (*namedType) typeNode()      {}
func (*namedType) namedTypeNode() {}

// Kind returns KindNamedType.
func (*namedType) Kind() NodeKind { return KindNamedType }

// Span returns the source span of the named type.
func (n *namedType) Span() Span { return n.nodeSpan }

func (n *namedType) Sign() string    { return n.sign }
func (n *namedType) SignSpan() Span  { return n.signSpan }
func (n *namedType) SignTokIdx() int { return n.signTokIdx }
func (n *namedType) Name() Ident     { return n.name }
func (n *namedType) IsBuiltin() bool { return n.isBuiltin }
