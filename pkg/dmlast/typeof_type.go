// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TypeofType represents a `typeof expr` or `typeof(expr)` type.
type TypeofType interface {
	TypeExpr
	Expr() Expr
	typeofTypeNode()
}

type typeofType struct {
	expr     Expr
	nodeSpan Span
}

func (*typeofType) node()           {}
func (*typeofType) typeNode()       {}
func (*typeofType) typeofTypeNode() {}

// Kind returns KindTypeofType.
func (*typeofType) Kind() NodeKind { return KindTypeofType }

// Span returns the source span of the typeof type.
func (t *typeofType) Span() Span { return t.nodeSpan }

func (t *typeofType) Expr() Expr { return t.expr }
