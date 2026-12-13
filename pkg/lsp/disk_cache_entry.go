// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
	"go.lsp.dev/protocol"
)

type diskCacheEntry struct {
	hash          stream.Hash
	buf           *stream.HashedBuffer
	ast           dmlast.File
	inspector     *dmlast.Inspector
	symbols       *FileSymbols
	semanticSpans []semanticSpan
	docSymbols    []protocol.DocumentSymbol
	diagnostics   []protocol.Diagnostic
}

func dataFromDisk(entry diskCacheEntry) parsedCacheData {
	return parsedCacheData{
		buf:           entry.buf,
		ast:           entry.ast,
		inspector:     entry.inspector,
		symbols:       entry.symbols,
		semanticSpans: entry.semanticSpans,
		docSymbols:    entry.docSymbols,
		diagnostics:   entry.diagnostics,
	}
}

func mergeDiskEntry(
	cur *diskCacheEntry,
	src parsedCacheData,
) parsedCacheData {
	if cur.buf == nil {
		cur.buf = src.buf
	}
	if cur.ast == nil {
		cur.ast = src.ast
	}
	if cur.inspector == nil && src.inspector != nil {
		cur.inspector = src.inspector
	}
	if cur.symbols == nil && src.symbols != nil {
		cur.symbols = src.symbols
	}
	if cur.semanticSpans == nil && src.semanticSpans != nil {
		cur.semanticSpans = src.semanticSpans
	}
	if cur.docSymbols == nil && src.docSymbols != nil {
		cur.docSymbols = src.docSymbols
	}
	if cur.diagnostics == nil && src.diagnostics != nil {
		cur.diagnostics = src.diagnostics
	}
	return dataFromDisk(*cur)
}
