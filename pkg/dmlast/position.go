// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Position describes an arbitrary source location in both rune and UTF-16 units.
type Position struct {
	filename string
	offset   int
	line     int
	column   int
	utf16Col uint32
}

// Filename returns the source file name or path.
func (p Position) Filename() string { return p.filename }

// Offset returns the 0-based UTF-8 byte offset.
func (p Position) Offset() int { return p.offset }

// Line returns the 1-based line number.
func (p Position) Line() int { return p.line }

// Column returns the 1-based rune column number.
func (p Position) Column() int { return p.column }

// UTF16Col returns the 0-based UTF-16 code-unit column offset.
func (p Position) UTF16Col() uint32 { return p.utf16Col }
