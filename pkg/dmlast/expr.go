// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Expr is implemented by all expression nodes.
type Expr interface {
	Node
	exprNode()
}
