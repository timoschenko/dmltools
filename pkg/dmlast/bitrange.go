// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Bitrange represents a bitrange specification `@ [msb:lsb]` or `@ [bit]`.
type Bitrange struct {
	MSB      Expr
	LSB      Expr
	NodeSpan Span
}

// Span returns the source span of the bitrange.
func (b *Bitrange) Span() Span { return b.NodeSpan }
