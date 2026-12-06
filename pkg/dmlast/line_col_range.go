// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// LineColRange represents a 0-based line and UTF-16 code-unit range suitable
// for LSP protocol responses.
type LineColRange struct {
	startLine uint32
	startChar uint32
	endLine   uint32
	endChar   uint32
}

// NewLineColRange constructs a LineColRange from 0-based line and UTF-16
// code-unit coordinates.
func NewLineColRange(
	startLine, startChar, endLine, endChar uint32,
) LineColRange {
	return LineColRange{
		startLine: startLine,
		startChar: startChar,
		endLine:   endLine,
		endChar:   endChar,
	}
}

// StartLine returns the 0-based start line.
func (r LineColRange) StartLine() uint32 { return r.startLine }

// StartChar returns the 0-based UTF-16 start character offset.
func (r LineColRange) StartChar() uint32 { return r.startChar }

// EndLine returns the 0-based end line.
func (r LineColRange) EndLine() uint32 { return r.endLine }

// EndChar returns the 0-based UTF-16 end character offset.
func (r LineColRange) EndChar() uint32 { return r.endChar }
