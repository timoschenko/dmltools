// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Decl is implemented by all declaration nodes.
type Decl interface {
	Node
	declNode()
}
