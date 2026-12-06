// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"errors"
	"path/filepath"
	"strings"

	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

// CanonicalPath converts a file URI or file path into a clean, absolute
// filesystem path for uniform map indexing.
func CanonicalPath(pathOrURI string) (string, error) {
	if strings.TrimSpace(pathOrURI) == "" {
		return "", errors.New("empty path or URI")
	}

	if strings.HasPrefix(pathOrURI, "file://") {
		u, err := uri.Parse(pathOrURI)
		if err == nil && u.IsFile() {
			pathOrURI = u.FsPath()
		} else {
			pathOrURI = strings.TrimPrefix(pathOrURI, "file://")
		}
	}

	clean := filepath.Clean(pathOrURI)
	abs, err := filepath.Abs(clean)
	if err != nil {
		return clean, nil
	}
	return abs, nil
}

func computeLineOffsets(content string) []int {
	offsets := []int{0}
	for i := range content {
		if content[i] == '\n' {
			offsets = append(offsets, i+1)
		}
	}
	return offsets
}

func utf16RuneLen(r rune) int {
	if r >= 0x10000 {
		return 2
	}
	return 1
}

func utf16ColToByteCol(lineText string, utf16Col uint32) int {
	target := int(utf16Col)
	if target <= 0 {
		return 0
	}
	utf16Count := 0
	for i, r := range lineText {
		if utf16Count >= target {
			return i
		}
		utf16Count += utf16RuneLen(r)
	}
	return len(lineText)
}

func lineAndByteColFromOffsets(
	content string,
	lineOffsets []int,
	pos protocol.Position,
) (string, int, bool) {
	line := int(pos.Line)
	if line < 0 || line >= len(lineOffsets) {
		return "", 0, false
	}

	lineStart := lineOffsets[line]
	lineEnd := len(content)
	if line+1 < len(lineOffsets) {
		lineEnd = lineOffsets[line+1]
	}

	lineText := strings.TrimRight(content[lineStart:lineEnd], "\r\n")
	byteCol := utf16ColToByteCol(lineText, pos.Character)
	return lineText, byteCol, true
}

// LineAndByteCol extracts the line at pos.Line and converts pos.Character
// (UTF-16 code units) into a byte offset within that line.
func LineAndByteCol(
	content string,
	pos protocol.Position,
) (string, int, bool) {
	offsets := computeLineOffsets(content)
	return lineAndByteColFromOffsets(content, offsets, pos)
}

func byteOffsetInContent(
	content string,
	lineOffsets []int,
	pos protocol.Position,
) (int, bool) {
	_, byteCol, ok := lineAndByteColFromOffsets(content, lineOffsets, pos)
	if !ok {
		return 0, false
	}
	return lineOffsets[int(pos.Line)] + byteCol, true
}
