// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"
	"math"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
	"github.com/timoschenko/dmltools/pkg/printer"
	"go.lsp.dev/protocol"
)

// FormatDocument formats the DML document identified by uriStr and returns
// minimal, non-overlapping whole-line TextEdits if changes were produced.
// Syntax errors, unsupported DML versions (such as dml 1.2;), empty files,
// and already-formatted files return nil, nil.
func FormatDocument(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	cfg FormatConfig,
	lspOpts protocol.FormattingOptions,
) ([]protocol.TextEdit, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	path, content, lineOffsets, buf, err := loadDocumentForFormatting(
		fsCache,
		uriStr,
	)
	if err != nil {
		return nil, err
	}
	if len(content) == 0 {
		return nil, nil
	}

	tabWidth := 0
	if lspOpts.TabSize > 0 {
		if lspOpts.TabSize > math.MaxInt32 {
			tabWidth = math.MaxInt32
		} else {
			tabWidth = int(lspOpts.TabSize)
		}
	}

	res, err := printer.FormatBuffer(path, buf, printer.FormatOptions{
		LineCap:  cfg.LineLength,
		TabWidth: tabWidth,
		Fast:     cfg.Fast,
	})
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, err
	}
	if res.UnimplementedVersion != "" || len(res.SyntaxErrors) > 0 ||
		res.HasParserError || !res.Changed {
		return nil, nil
	}

	lineEdits := res.LineEdits()
	if len(lineEdits) == 0 {
		return nil, nil
	}
	return lineEditsToProtocolTextEdits(content, lineOffsets, lineEdits), nil
}

func lineEditsToProtocolTextEdits(
	content string,
	lineOffsets []int,
	lineEdits []printer.LineEdit,
) []protocol.TextEdit {
	if len(lineEdits) == 0 {
		return nil
	}
	oldLineCount := len(lineOffsets)
	if len(content) > 0 && content[len(content)-1] == '\n' {
		oldLineCount--
	}

	edits := make([]protocol.TextEdit, len(lineEdits))
	for i, le := range lineEdits {
		edits[i] = protocol.TextEdit{
			Range: protocol.Range{
				Start: lineBoundaryPosition(
					content,
					lineOffsets,
					oldLineCount,
					le.OldStart,
				),
				End: lineBoundaryPosition(
					content,
					lineOffsets,
					oldLineCount,
					le.OldEnd,
				),
			},
			NewText: le.NewText(),
		}
	}
	return edits
}

func lineBoundaryPosition(
	content string,
	lineOffsets []int,
	oldLineCount int,
	lineIdx int,
) protocol.Position {
	if lineIdx >= oldLineCount {
		return documentEndPosition(content, lineOffsets)
	}
	return protocol.Position{
		Line:      uint32(lineIdx), //nolint:gosec // lineIdx >= 0
		Character: 0,
	}
}

func loadDocumentForFormatting(
	fsCache *FsCache,
	uriStr string,
) (string, string, []int, *stream.HashedBuffer, error) {
	if entry, ok := fsCache.Get(uriStr); ok {
		buf := entry.Buffer.Clone()
		if buf == nil {
			buf = stream.NewHashedBufferFromString(entry.Path, entry.Content)
		}
		return entry.Path, entry.Content, entry.lineOffsets, buf, nil
	}

	canonical, err := CanonicalPath(uriStr)
	if err != nil {
		return "", "", nil, nil, err
	}
	raw, err := fsCache.ReadFile(canonical)
	if err != nil {
		return "", "", nil, nil, err
	}
	content := string(raw)
	return canonical,
		content,
		computeLineOffsets(content),
		stream.NewHashedBufferFromString(canonical, content),
		nil
}

func documentEndPosition(
	content string,
	lineOffsets []int,
) protocol.Position {
	if len(lineOffsets) == 0 {
		return protocol.Position{}
	}
	lastLine := len(lineOffsets) - 1
	lastLineText := content[lineOffsets[lastLine]:]
	return protocol.Position{
		Line:      uint32(lastLine), //nolint:gosec // lastLine >= 0
		Character: dmlast.UTF16Len(lastLineText),
	}
}
