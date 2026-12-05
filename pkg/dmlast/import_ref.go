// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ImportRef describes an import statement's unquoted target and 1-based line
// and 0-based column coordinates.
type ImportRef struct {
	Name   string
	Line   int
	Column int
}
