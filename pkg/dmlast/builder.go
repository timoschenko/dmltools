// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"slices"
	"strings"

	"github.com/antlr4-go/antlr/v4"
	"github.com/timoschenko/dmltools/pkg/dmlex"
)

type builder struct {
	mode         ParseMode
	src          *Source
	contentLen   int
	cts          *antlr.CommonTokenStream
	allTokens    []antlr.Token
	rawToTokIdx  []int
	tokens       []Token
	hasHashedBuf bool
	runeToByte   []int
}

func buildFile(
	dmlexFile *dmlex.File,
	dmlTree dmlex.IDmlContext,
	errListener *dmlex.ErrorListener,
	src *Source,
	mode ParseMode,
) File {
	out := &fileNode{
		source: src,
	}

	b := &builder{
		mode:       mode,
		src:        src,
		contentLen: len(src.Content()),
	}

	if dmlexFile != nil && dmlexFile.InputStream != nil {
		if _, isHB := dmlexFile.InputStream.(interface{ GetRawString() string }); !isHB {
			b.hasHashedBuf = false
			b.runeToByte = buildRuneToByteTable(src.Content())
		} else {
			b.hasHashedBuf = true
		}
	} else {
		b.hasHashedBuf = true
	}

	if dmlexFile != nil && dmlexFile.Parser != nil {
		if cts, ok := dmlexFile.Parser.GetTokenStream().(*antlr.CommonTokenStream); ok &&
			cts != nil {
			cts.Fill()
			b.cts = cts
			b.allTokens = cts.GetAllTokens()
			if mode == ParseFull {
				b.buildTokenSlice()
			}
		}
		if dmlexFile.Parser.HasError() {
			out.hasSyntaxErrors = true
		}
	}

	if errListener != nil && len(errListener.Errors) > 0 {
		out.diagnostics = make([]*Diagnostic, 0, len(errListener.Errors))
		for _, e := range errListener.Errors {
			diag := wrapDiagnostic(e, src)
			out.diagnostics = append(out.diagnostics, diag)
			if !diag.IsWarning() {
				out.hasSyntaxErrors = true
			}
		}
	}

	if mode == ParseFull {
		out.tokens = b.tokens
	}

	if dmlTree == nil {
		return out
	}

	if dmlTag := dmlTree.DmlTag(); dmlTag != nil {
		out.version = b.buildVersionDecl(dmlTag)
	}
	if provTag := dmlTree.ProvisionalTag(); provTag != nil &&
		mode != ParseImportsOnly {
		if prov := b.buildProvisionalDecl(provTag); prov != nil {
			out.provisionals = append(out.provisionals, prov)
		}
	}
	if devTag := dmlTree.DeviceTag(); devTag != nil {
		out.device = b.buildDeviceDecl(devTag)
	}
	if bitTag := dmlTree.BitorderTag(); bitTag != nil &&
		mode != ParseImportsOnly {
		out.bitorder = b.buildBitorderDecl(bitTag)
	}
	if stmts := dmlTree.DeviceStatements(); stmts != nil {
		out.decls = b.buildDeviceStatements(stmts)
	}

	return out
}

func buildRuneToByteTable(s string) []int {
	table := make([]int, 0, len(s)+1)
	for i := range s {
		table = append(table, i)
	}
	table = append(table, len(s))
	return table
}

func (b *builder) buildTokenSlice() {
	b.tokens = make([]Token, 0, len(b.allTokens))
	b.rawToTokIdx = make([]int, len(b.allTokens))
	for i := range b.rawToTokIdx {
		b.rawToTokIdx[i] = -1
	}

	for _, tok := range b.allTokens {
		if tok == nil || tok.GetTokenType() == antlr.TokenEOF {
			continue
		}
		dmlexType := dmlex.GetTokenType(tok)
		kind := mapTokenKind(dmlexType)
		ch := ChannelDefault
		if tok.GetChannel() != antlr.TokenDefaultChannel {
			if kind.IsComment() {
				ch = ChannelComment
			} else {
				ch = ChannelWhitespace
			}
		}
		idx := len(b.tokens)
		rawIdx := tok.GetTokenIndex()
		if rawIdx >= 0 {
			for len(b.rawToTokIdx) <= rawIdx {
				b.rawToTokIdx = append(b.rawToTokIdx, -1)
			}
			b.rawToTokIdx[rawIdx] = idx
		}
		b.tokens = append(b.tokens, Token{
			kind:    kind,
			channel: ch,
			text:    tok.GetText(),
			span:    b.tokSpan(tok),
			index:   idx,
			line:    tok.GetLine(),
			column:  tok.GetColumn() + 1,
		})
	}
}

func (b *builder) mapTokIdx(tok antlr.Token) int {
	if tok == nil || tok.GetTokenType() == antlr.TokenEOF {
		return -1
	}
	rawIdx := tok.GetTokenIndex()
	if rawIdx >= 0 && rawIdx < len(b.rawToTokIdx) {
		return b.rawToTokIdx[rawIdx]
	}
	return -1
}

func (b *builder) toByteOffset(raw int) int {
	if raw < 0 {
		return -1
	}
	if b.hasHashedBuf || len(b.runeToByte) == 0 {
		return min(raw, b.contentLen)
	}
	if raw >= len(b.runeToByte) {
		return b.contentLen
	}
	return b.runeToByte[raw]
}

func (b *builder) tokSpan(tok antlr.Token) Span {
	if tok == nil || tok.GetTokenType() == antlr.TokenEOF ||
		tok.GetStart() < 0 {
		return InvalidSpan
	}
	start := b.toByteOffset(tok.GetStart())
	if start < 0 {
		return InvalidSpan
	}
	if tok.GetStop() < tok.GetStart() {
		return Span{start: start, end: start}
	}
	stopRune := tok.GetStop()
	end := b.toByteOffset(stopRune + 1)
	if b.hasHashedBuf {
		end = min(b.contentLen, tok.GetStop()+1)
	}
	if end < start {
		end = start
	}
	return Span{start: start, end: end}
}

func (b *builder) ruleSpan(ctx antlr.ParserRuleContext) Span {
	if ctx == nil {
		return InvalidSpan
	}
	startTok := ctx.GetStart()
	if startTok == nil || startTok.GetStart() < 0 {
		return InvalidSpan
	}
	start := b.toByteOffset(startTok.GetStart())
	if start < 0 {
		return InvalidSpan
	}
	end := start
	stopTok := ctx.GetStop()
	if stopTok != nil {
		if stopTok.GetTokenType() == antlr.TokenEOF {
			if e := b.toByteOffset(stopTok.GetStart()); e >= start {
				end = e
			}
		} else if stopTok.GetStop() >= startTok.GetStart() {
			if sp := b.tokSpan(stopTok); sp.IsValid() && sp.end >= start {
				end = sp.end
			}
		}
	}
	return Span{start: start, end: end}
}

func spanMerge(a, c Span) Span {
	if !a.IsValid() {
		return c
	}
	if !c.IsValid() {
		return a
	}
	return Span{
		start: min(a.start, c.start),
		end:   max(a.end, c.end),
	}
}

func (b *builder) identFromRule(ctx antlr.ParserRuleContext) Ident {
	if ctx == nil || ctx.GetStart() == nil {
		return nil
	}
	// Avoid turning error recovery tokens into spurious identifiers.
	if ctx.GetChildCount() == 0 {
		return nil
	}
	if _, isErr := ctx.GetChild(0).(antlr.ErrorNode); isErr &&
		ctx.GetChildCount() == 1 {
		return nil
	}
	tok := ctx.GetStart()
	if tok.GetTokenType() == antlr.TokenEOF {
		return nil
	}
	name := ctx.GetText()
	if name == "" || name == "<missing IDENTIFIER>" {
		return nil
	}
	return &identNode{
		name:     name,
		nodeSpan: b.ruleSpan(ctx),
		tokIdx:   b.mapTokIdx(tok),
	}
}

func (b *builder) buildObjident(ctx dmlex.IObjidentContext) Ident {
	if ctx == nil {
		return nil
	}
	return b.identFromRule(ctx)
}

func (b *builder) buildIdent(ctx dmlex.IIdentContext) Ident {
	if ctx == nil {
		return nil
	}
	return b.identFromRule(ctx)
}

func (b *builder) buildObjidentList(ids []dmlex.IObjidentContext) []Ident {
	if len(ids) == 0 {
		return nil
	}
	out := make([]Ident, 0, len(ids))
	for _, oid := range ids {
		if id := b.buildObjident(oid); id != nil {
			out = append(out, id)
		}
	}
	return out
}

func (b *builder) buildIdentList(il dmlex.IIdentListContext) []Ident {
	if il == nil {
		return nil
	}
	raw := il.AllIdent()
	out := make([]Ident, 0, len(raw))
	for _, idCtx := range raw {
		if id := b.buildIdent(idCtx); id != nil {
			out = append(out, id)
		}
	}
	return out
}

func (b *builder) extractDocComment(
	ctx antlr.ParserRuleContext,
) CommentGroup {
	if b.mode == ParseImportsOnly || b.cts == nil || ctx == nil {
		return nil
	}
	startTok := ctx.GetStart()
	if startTok == nil {
		return nil
	}
	startIdx := startTok.GetTokenIndex()
	if startIdx <= 0 {
		return nil
	}

	hidden := b.cts.GetHiddenTokensToLeft(startIdx, antlr.TokenHiddenChannel)
	if len(hidden) == 0 {
		return nil
	}

	prevDefaultEndLine := b.prevDefaultTokenEndLine(startIdx)
	nextExpectedLine := startTok.GetLine()

	var collected []Comment
	for _, ht := range slices.Backward(hidden) {
		if ht == nil {
			continue
		}
		tt := dmlex.GetTokenType(ht)
		if !tt.IsComment() {
			continue
		}
		// Never steal a sticky trailing comment from the previous statement's
		// ending line.
		if prevDefaultEndLine > 0 && ht.GetLine() == prevDefaultEndLine {
			break
		}
		text := strings.TrimRight(ht.GetText(), "\r\n")
		endLine := ht.GetLine() + strings.Count(text, "\n")
		if endLine < nextExpectedLine-1 {
			break
		}
		collected = append(collected, &commentNode{
			text:     text,
			nodeSpan: b.tokSpan(ht),
			tokIdx:   b.mapTokIdx(ht),
		})
		nextExpectedLine = ht.GetLine()
	}

	if len(collected) == 0 {
		return nil
	}
	// Reverse into source order.
	for i, j := 0, len(collected)-1; i < j; i, j = i+1, j-1 {
		collected[i], collected[j] = collected[j], collected[i]
	}
	return &commentGroup{list: collected}
}

func (b *builder) prevDefaultTokenEndLine(beforeRawIdx int) int {
	for i := beforeRawIdx - 1; i >= 0 && i < len(b.allTokens); i-- {
		tok := b.allTokens[i]
		if tok == nil || tok.GetChannel() != antlr.TokenDefaultChannel {
			continue
		}
		return tok.GetLine() + strings.Count(tok.GetText(), "\n")
	}
	return 0
}
