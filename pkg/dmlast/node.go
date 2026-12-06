// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Node is implemented by all DML AST nodes.
type Node interface {
	Span() Span
	Kind() NodeKind
	node()
}
