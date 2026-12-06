// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

const (
	semTokComment    uint32 = 0
	semTokKeyword    uint32 = 1
	semTokModifier   uint32 = 2
	semTokString     uint32 = 3
	semTokNumber     uint32 = 4
	semTokOperator   uint32 = 5
	semTokInterface  uint32 = 6
	semTokClass      uint32 = 7
	semTokProperty   uint32 = 8
	semTokMethod     uint32 = 9
	semTokFunction   uint32 = 10
	semTokParameter  uint32 = 11
	semTokVariable   uint32 = 12
	semTokEnumMember uint32 = 13
	semTokEvent      uint32 = 14
	semTokType       uint32 = 15
	semTokStruct     uint32 = 16
	semTokLabel      uint32 = 17
)

const (
	semModDeclaration    uint32 = 1 << 0
	semModDefinition     uint32 = 1 << 1
	semModReadonly       uint32 = 1 << 2
	semModStatic         uint32 = 1 << 3
	semModAbstract       uint32 = 1 << 4
	semModDefaultLibrary uint32 = 1 << 5
)

// SemanticTokensLegend returns the semantic token types and modifiers legend
// advertised during LSP initialization.
func SemanticTokensLegend() protocol.SemanticTokensLegend {
	return protocol.SemanticTokensLegend{
		TokenTypes: []string{
			"comment",
			"keyword",
			"modifier",
			"string",
			"number",
			"operator",
			"interface",
			"class",
			"property",
			"method",
			"function",
			"parameter",
			"variable",
			"enumMember",
			"event",
			"type",
			"struct",
			"label",
		},
		TokenModifiers: []string{
			"declaration",
			"definition",
			"readonly",
			"static",
			"abstract",
			"defaultLibrary",
		},
	}
}

// ComputeSemanticTokens computes encoded LSP semantic tokens for the full
// document identified by uriStr.
func ComputeSemanticTokens(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
) (*protocol.SemanticTokens, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	spans, err := fsCache.getOrComputeSemanticSpans(uriStr)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return &protocol.SemanticTokens{
		Data: encodeSemanticSpans(spans),
	}, nil
}

// ComputeSemanticTokensRange computes encoded LSP semantic tokens overlapping
// rng for the document identified by uriStr.
func ComputeSemanticTokensRange(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	rng protocol.Range,
) (*protocol.SemanticTokens, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	spans, err := fsCache.getOrComputeSemanticSpans(uriStr)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	filtered := filterSpansInRange(spans, rng)
	return &protocol.SemanticTokens{
		Data: encodeSemanticSpans(filtered),
	}, nil
}

func buildSemanticSpans(file dmlast.File, syms *FileSymbols) []semanticSpan {
	if file == nil || len(file.Tokens()) == 0 {
		return nil
	}

	tokens := file.Tokens()
	classes := make([]tokenClass, len(tokens))
	for i := range tokens {
		classes[i] = classifyLexerToken(&tokens[i])
	}

	src := file.Source()
	if !file.IsDML12() {
		collector := &semanticTokenCollector{
			src:     src,
			tokens:  tokens,
			classes: classes,
			syms:    syms,
		}
		dmlast.WalkFunc(file, collector.enter, collector.exit)
	}

	spans := make([]semanticSpan, 0, len(tokens))
	for i := range tokens {
		cls := classes[i]
		if !cls.active {
			continue
		}
		spans = appendTokenSpans(spans, src, &tokens[i], cls)
	}
	return spans
}
