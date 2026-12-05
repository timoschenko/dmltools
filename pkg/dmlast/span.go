// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Span represents a half-open UTF-8 byte range [Start, End) in a Source.
// A negative Start indicates an invalid or synthetic span.
type Span struct {
	Start int
	End   int
}

// InvalidSpan represents an unavailable or synthetic source location.
var InvalidSpan = Span{Start: -1, End: -1}

// IsValid reports whether s represents a non-negative byte span.
func (s Span) IsValid() bool {
	return s.Start >= 0 && s.End >= s.Start
}

// Contains reports whether offset falls inside [s.Start, s.End].
func (s Span) Contains(offset int) bool {
	return s.IsValid() && offset >= s.Start && offset <= s.End
}
