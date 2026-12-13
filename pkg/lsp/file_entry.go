// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/fs/lookup"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
	"go.lsp.dev/protocol"
)

// FileEntry represents an in-memory document buffer and its line metadata.
type FileEntry struct {
	Path          string
	Version       int32
	Content       string
	Buffer        *stream.HashedBuffer
	AST           dmlast.File
	inspector     *dmlast.Inspector
	Symbols       *FileSymbols
	semanticSpans []semanticSpan
	docSymbols    []protocol.DocumentSymbol
	diagnostics   []protocol.Diagnostic
	modTime       time.Time
	lineOffsets   []int
}

// Name returns the file's base name.
func (e *FileEntry) Name() string { return filepath.Base(e.Path) }

// Size returns the byte length of the content.
func (e *FileEntry) Size() int64 { return int64(len(e.Content)) }

// Mode returns standard read-write file mode.
func (e *FileEntry) Mode() os.FileMode { return 0o644 }

// ModTime returns the time of the last modification.
func (e *FileEntry) ModTime() time.Time { return e.modTime }

// IsDir reports whether the entry represents a directory.
func (e *FileEntry) IsDir() bool { return false }

// Sys returns underlying raw info (nil for in-memory files).
func (e *FileEntry) Sys() any { return nil }

func (e *FileEntry) toFileMeta() lookup.FileMeta {
	return lookup.FileMeta{
		Name:    e.Name(),
		Size:    e.Size(),
		Mode:    e.Mode(),
		ModTime: e.modTime,
	}
}

// LineAndByteCol extracts the line at pos.Line and converts pos.Character
// (UTF-16 code units) into a byte offset within that line using precomputed
// line offsets.
func (e *FileEntry) LineAndByteCol(
	pos protocol.Position,
) (string, int, bool) {
	return lineAndByteColFromOffsets(e.Content, e.lineOffsets, pos)
}

// OffsetAt converts an LSP Position (line, character counted in UTF-16 code units)
// into a byte index within the buffer Content.
func (e *FileEntry) OffsetAt(pos protocol.Position) (int, error) {
	line := int(pos.Line)
	char := int(pos.Character)

	if line < 0 || line > len(e.lineOffsets) {
		return 0, fmt.Errorf(
			"line %d out of bounds (total %d)",
			line,
			len(e.lineOffsets),
		)
	}

	if line == len(e.lineOffsets) {
		if char == 0 {
			return len(e.Content), nil
		}
		return 0, fmt.Errorf(
			"line %d character %d out of bounds (at EOF)",
			line,
			char,
		)
	}

	lineStart := e.lineOffsets[line]
	lineEnd := len(e.Content)
	if line+1 < len(e.lineOffsets) {
		lineEnd = e.lineOffsets[line+1]
	}

	lineText := e.Content[lineStart:lineEnd]

	byteOffset := 0
	utf16Count := 0

	for i, r := range lineText {
		if utf16Count >= char {
			return lineStart + i, nil
		}
		if r == '\n' || r == '\r' {
			break
		}
		utf16Count += utf16RuneLen(r)
		byteOffset = i + len(string(r))
	}

	if utf16Count == char {
		return lineStart + byteOffset, nil
	}

	return 0, fmt.Errorf(
		"character %d out of bounds on line %d (line length %d)",
		char,
		line,
		utf16Count,
	)
}

// ApplyEdit replaces the text range rng with replacement and updates line offsets.
func (e *FileEntry) ApplyEdit(rng protocol.Range, replacement string) error {
	startOffset, err := e.OffsetAt(rng.Start)
	if err != nil {
		return fmt.Errorf("invalid range start: %w", err)
	}

	endOffset, err := e.OffsetAt(rng.End)
	if err != nil {
		return fmt.Errorf("invalid range end: %w", err)
	}

	if startOffset > endOffset {
		return fmt.Errorf(
			"range start offset %d > end offset %d",
			startOffset,
			endOffset,
		)
	}

	e.SetContent(e.Content[:startOffset] + replacement + e.Content[endOffset:])
	return nil
}

// SetContent replaces the entire buffer content.
func (e *FileEntry) SetContent(newContent string) {
	e.Content = newContent
	e.Buffer = stream.NewHashedBufferFromString(e.Path, newContent)
	e.lineOffsets = computeLineOffsets(e.Content)
	e.modTime = time.Now()
	e.AST = nil
	e.inspector = nil
	e.Symbols = nil
	e.semanticSpans = nil
	e.docSymbols = nil
	e.diagnostics = nil
}
