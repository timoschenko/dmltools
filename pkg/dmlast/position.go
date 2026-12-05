// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Position describes an arbitrary source location in both rune and UTF-16 units.
type Position struct {
	Filename string
	Offset   int
	Line     int
	Column   int
	UTF16Col uint32
}
