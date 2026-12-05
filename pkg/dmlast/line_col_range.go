// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// LineColRange represents a 0-based line and UTF-16 code-unit range suitable
// for LSP protocol responses.
type LineColRange struct {
	StartLine uint32
	StartChar uint32
	EndLine   uint32
	EndChar   uint32
}
