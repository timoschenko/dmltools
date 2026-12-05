// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// HookType represents a `hook(Params...)` type.
type HookType struct {
	Params   []*FieldVar
	NodeSpan Span
}

// Span returns the source span of the hook type.
func (h *HookType) Span() Span { return h.NodeSpan }
func (*HookType) typeNode()    {}
