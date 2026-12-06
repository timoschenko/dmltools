// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Span represents a half-open UTF-8 byte range [Start, End) in a Source.
// A negative Start indicates an invalid or synthetic span.
type Span struct {
	start int
	end   int
}

// NewSpan constructs a Span covering the half-open byte range [start, end).
func NewSpan(start, end int) Span {
	return Span{start: start, end: end}
}

// InvalidSpan represents an unavailable or synthetic source location.
var InvalidSpan = Span{start: -1, end: -1}

// Start returns the inclusive start byte offset of the span.
func (s Span) Start() int {
	return s.start
}

// End returns the exclusive end byte offset of the span.
func (s Span) End() int {
	return s.end
}

// IsValid reports whether s represents a non-negative byte span.
func (s Span) IsValid() bool {
	return s.start >= 0 && s.end >= s.start
}

// Contains reports whether offset falls inside [s.Start(), s.End()].
func (s Span) Contains(offset int) bool {
	return s.IsValid() && offset >= s.start && offset <= s.end
}
