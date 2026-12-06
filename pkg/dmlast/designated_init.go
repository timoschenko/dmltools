// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// DesignatedInit represents `.Field = Value` inside a compound initializer.
type DesignatedInit interface {
	Expr
	Field() Ident
	Value() Expr
	designatedInitNode()
}

type designatedInit struct {
	field    Ident
	value    Expr
	nodeSpan Span
}

func (*designatedInit) node()               {}
func (*designatedInit) exprNode()           {}
func (*designatedInit) designatedInitNode() {}

// Kind returns KindDesignatedInit.
func (*designatedInit) Kind() NodeKind { return KindDesignatedInit }

// Span returns the source span of the designated initializer.
func (d *designatedInit) Span() Span { return d.nodeSpan }

func (d *designatedInit) Field() Ident { return d.field }
func (d *designatedInit) Value() Expr  { return d.value }
