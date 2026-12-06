// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CompoundLit represents a C brace initializer `{ Elems... }`.
type CompoundLit interface {
	Expr
	Elems() []Expr
	HasEllipsis() bool
	compoundLitNode()
}

type compoundLit struct {
	elems       []Expr
	hasEllipsis bool
	nodeSpan    Span
}

func (*compoundLit) node()            {}
func (*compoundLit) exprNode()        {}
func (*compoundLit) compoundLitNode() {}

// Kind returns KindCompoundLit.
func (*compoundLit) Kind() NodeKind { return KindCompoundLit }

// Span returns the source span of the compound initializer.
func (c *compoundLit) Span() Span { return c.nodeSpan }

func (c *compoundLit) Elems() []Expr     { return c.elems }
func (c *compoundLit) HasEllipsis() bool { return c.hasEllipsis }
