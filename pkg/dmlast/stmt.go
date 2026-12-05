// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Stmt is implemented by all statement nodes.
type Stmt interface {
	Node
	stmtNode()
}
