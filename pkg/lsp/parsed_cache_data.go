// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

type cacheArtifacts uint8

const (
	artifactAST cacheArtifacts = 1 << iota
	artifactInspector
	artifactSymbols
	artifactSemanticSpans
	artifactDocSymbols
	artifactDiagnostics
)

type parsedCacheData struct {
	buf           *stream.HashedBuffer
	ast           dmlast.File
	inspector     *dmlast.Inspector
	symbols       *FileSymbols
	semanticSpans []semanticSpan
	docSymbols    []protocol.DocumentSymbol
	diagnostics   []protocol.Diagnostic
}

func hasAllArtifacts(d parsedCacheData, want cacheArtifacts) bool {
	if d.ast == nil {
		return false
	}
	if want&artifactInspector != 0 && d.inspector == nil {
		return false
	}
	if want&artifactSymbols != 0 && d.symbols == nil {
		return false
	}
	if want&artifactSemanticSpans != 0 && d.semanticSpans == nil {
		return false
	}
	if want&artifactDocSymbols != 0 && d.docSymbols == nil {
		return false
	}
	if want&artifactDiagnostics != 0 && d.diagnostics == nil {
		return false
	}
	return true
}

func computeMissingArtifacts(
	d *parsedCacheData,
	docURI uri.URI,
	want cacheArtifacts,
) {
	if d.ast == nil {
		d.ast = dmlast.ParseBuffer(d.buf.Clone(), dmlast.ParseFull)
		d.inspector = nil
		d.symbols = nil
		d.semanticSpans = nil
		d.docSymbols = nil
		d.diagnostics = nil
	}
	if want&(artifactSymbols|artifactSemanticSpans) != 0 && d.symbols == nil {
		d.symbols = ExtractFileSymbols(docURI, d.ast)
	}
	if want&artifactInspector != 0 && d.inspector == nil {
		d.inspector = dmlast.NewInspector(d.ast)
	}
	if want&artifactSemanticSpans != 0 && d.semanticSpans == nil {
		d.semanticSpans = buildSemanticSpans(d.ast, d.symbols)
	}
	if want&artifactDocSymbols != 0 && d.docSymbols == nil {
		d.docSymbols = ExtractDocumentSymbols(d.ast)
	}
	if want&artifactDiagnostics != 0 && d.diagnostics == nil {
		d.diagnostics = extractDiagnostics(d.ast)
	}
}

func dataFromOverlay(entry *FileEntry) parsedCacheData {
	return parsedCacheData{
		buf:           entry.Buffer,
		ast:           entry.AST,
		inspector:     entry.inspector,
		symbols:       entry.Symbols,
		semanticSpans: entry.semanticSpans,
		docSymbols:    entry.docSymbols,
		diagnostics:   entry.diagnostics,
	}
}

func mergeOverlayData(cur *FileEntry, src parsedCacheData) parsedCacheData {
	if cur.AST == nil {
		cur.AST = src.ast
	}
	if cur.inspector == nil && src.inspector != nil {
		cur.inspector = src.inspector
	}
	if cur.Symbols == nil && src.symbols != nil {
		cur.Symbols = src.symbols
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
	return dataFromOverlay(cur)
}
