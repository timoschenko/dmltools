// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/timoschenko/dmltools/pkg/fs/stream"
)

// Source holds immutable source content, its composite hash, and precomputed
// line-start byte offsets for fast coordinate conversions.
type Source struct {
	filename    string
	content     string
	hash        stream.Hash
	lineOffsets []int
}

// NewSource creates an immutable Source index for filename and content.
func NewSource(filename, content string, hash stream.Hash) *Source {
	offsets := computeLineOffsets(content)
	return &Source{
		filename:    filename,
		content:     content,
		hash:        hash,
		lineOffsets: offsets,
	}
}

func computeLineOffsets(content string) []int {
	offsets := []int{0}
	for i := range len(content) {
		if content[i] == '\n' {
			offsets = append(offsets, i+1)
		}
	}
	return offsets
}

// Filename returns the source file name or path.
func (s *Source) Filename() string {
	if s == nil {
		return ""
	}
	return s.filename
}

// Content returns the raw UTF-8 source text.
func (s *Source) Content() string {
	if s == nil {
		return ""
	}
	return s.content
}

// Hash returns the composite hash of the source text.
func (s *Source) Hash() stream.Hash {
	if s == nil {
		return stream.Hash{}
	}
	return s.hash
}

// LineCount returns the number of lines in the source text.
func (s *Source) LineCount() int {
	if s == nil {
		return 0
	}
	return len(s.lineOffsets)
}

// Text returns the source substring covered by span without copying.
func (s *Source) Text(span Span) string {
	if s == nil || !span.IsValid() || span.start >= len(s.content) {
		return ""
	}
	end := min(span.end, len(s.content))
	return s.content[span.start:end]
}

// LineText returns the raw text of the 1-based line without trailing CR/LF.
func (s *Source) LineText(line1 int) string {
	if s == nil || line1 < 1 || line1 > len(s.lineOffsets) {
		return ""
	}
	idx := line1 - 1
	start := s.lineOffsets[idx]
	end := len(s.content)
	if idx+1 < len(s.lineOffsets) {
		end = s.lineOffsets[idx+1]
	}
	return strings.TrimRight(s.content[start:end], "\r\n")
}

func (s *Source) lineIndexForOffset(offset int) int {
	if offset <= 0 || len(s.lineOffsets) == 0 {
		return 0
	}
	if offset > len(s.content) {
		offset = len(s.content)
	}
	idx := sort.Search(len(s.lineOffsets), func(i int) bool {
		return s.lineOffsets[i] > offset
	})
	return max(0, idx-1)
}

// LineCol converts a 0-based UTF-8 byte offset into 1-based line and 1-based
// rune column coordinates.
func (s *Source) LineCol(offset int) (line1, col1 int) {
	if s == nil || len(s.lineOffsets) == 0 {
		return 1, 1
	}
	if offset < 0 {
		offset = 0
	}
	if offset > len(s.content) {
		offset = len(s.content)
	}
	idx := s.lineIndexForOffset(offset)
	lineStart := s.lineOffsets[idx]
	runes := utf8.RuneCountInString(s.content[lineStart:offset])
	return idx + 1, runes + 1
}

// UTF16Pos converts a 0-based UTF-8 byte offset into 0-based line and UTF-16
// code-unit coordinates.
func (s *Source) UTF16Pos(offset int) (line0, char0 uint32) {
	if s == nil || len(s.lineOffsets) == 0 {
		return 0, 0
	}
	if offset < 0 {
		offset = 0
	}
	if offset > len(s.content) {
		offset = len(s.content)
	}
	idx := s.lineIndexForOffset(offset)
	lineStart := s.lineOffsets[idx]
	return uint32(idx), UTF16Len(s.content[lineStart:offset]) //nolint:gosec
}

// UTF16Range converts span into a 0-based line and UTF-16 code-unit range.
func (s *Source) UTF16Range(span Span) LineColRange {
	if s == nil || !span.IsValid() {
		return LineColRange{}
	}
	sl, sc := s.UTF16Pos(span.start)
	el, ec := s.UTF16Pos(span.end)
	return LineColRange{
		startLine: sl,
		startChar: sc,
		endLine:   el,
		endChar:   ec,
	}
}

// Position resolves a 0-based UTF-8 byte offset into a full Position.
func (s *Source) Position(offset int) Position {
	line1, col1 := s.LineCol(offset)
	_, char0 := s.UTF16Pos(offset)
	return Position{
		filename: s.Filename(),
		offset:   max(0, offset),
		line:     line1,
		column:   col1,
		utf16Col: char0,
	}
}

// UTF16Len returns the number of UTF-16 code units required to encode str.
func UTF16Len(str string) uint32 {
	var n uint32
	for _, r := range str {
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// RuneColToUTF16 converts a 0-based rune column on lineText to a 0-based
// UTF-16 code-unit offset.
func RuneColToUTF16(lineText string, runeCol int) uint32 {
	if runeCol <= 0 {
		return 0
	}
	var utf16Count uint32
	runesSeen := 0
	for _, r := range lineText {
		if runesSeen >= runeCol || r == '\n' || r == '\r' {
			break
		}
		if r >= 0x10000 {
			utf16Count += 2
		} else {
			utf16Count++
		}
		runesSeen++
	}
	return utf16Count
}
