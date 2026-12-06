// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package printer

import (
	"strings"
	"time"
)

// DefaultDiffContextLines is the number of unchanged context lines emitted
// around each unified diff hunk when ContextLines is not specified.
const DefaultDiffContextLines = 3

// LineEdit represents a contiguous whole-line replacement in a source
// document. Line indices are 0-based half-open intervals [OldStart, OldEnd)
// into the original lines and [NewStart, NewEnd) into the formatted lines.
type LineEdit struct {
	OldStart int
	OldEnd   int
	NewStart int
	NewEnd   int
	NewLines []string
}

// NewText returns the concatenated replacement text for this edit.
func (e LineEdit) NewText() string {
	if len(e.NewLines) == 0 {
		return ""
	}
	if len(e.NewLines) == 1 {
		return e.NewLines[0]
	}
	var b strings.Builder
	total := 0
	for _, line := range e.NewLines {
		total += len(line)
	}
	b.Grow(total)
	for _, line := range e.NewLines {
		b.WriteString(line)
	}
	return b.String()
}

// UnifiedDiffOptions configures unified diff generation.
type UnifiedDiffOptions struct {
	FromFile     string
	FromDate     string
	ToFile       string
	ToDate       string
	ContextLines int
}

// FormatDiffTimestamp formats t in black's UTC timestamp layout:
// "2006-01-02 15:04:05.000000+00:00".
func FormatDiffTimestamp(t time.Time) string {
	return t.UTC().Format("2006-01-02 15:04:05.000000+00:00")
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	lines := make([]string, 0, strings.Count(s, "\n")+1)
	start := 0
	for i := range len(s) {
		if s[i] == '\n' {
			lines = append(lines, s[start:i+1])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
