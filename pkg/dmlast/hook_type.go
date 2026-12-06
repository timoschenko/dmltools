// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// HookType represents a `hook(Params...)` type.
type HookType interface {
	TypeExpr
	FieldParamList
	hookTypeNode()
}

type hookType struct {
	params   []FieldVar
	nodeSpan Span
}

func (*hookType) node()         {}
func (*hookType) typeNode()     {}
func (*hookType) hookTypeNode() {}

// Kind returns KindHookType.
func (*hookType) Kind() NodeKind { return KindHookType }

// Span returns the source span of the hook type.
func (h *hookType) Span() Span { return h.nodeSpan }

func (h *hookType) Params() []FieldVar { return h.params }
