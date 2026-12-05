// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"
	"strings"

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

type semanticSpan struct {
	line      uint32
	startChar uint32
	length    uint32
	tokenType uint32
	modifiers uint32
}

type tokenClass struct {
	tokenType uint32
	modifiers uint32
	active    bool
}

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

func buildSemanticSpans(file *dmlast.File, syms *FileSymbols) []semanticSpan {
	if file == nil || len(file.Tokens) == 0 {
		return nil
	}

	classes := make([]tokenClass, len(file.Tokens))
	for i := range file.Tokens {
		classes[i] = classifyLexerToken(&file.Tokens[i])
	}

	if !file.IsDML12() {
		collector := &semanticTokenCollector{
			src:     file.Source,
			tokens:  file.Tokens,
			classes: classes,
			syms:    syms,
		}
		dmlast.WalkFunc(file, collector.enter, collector.exit)
	}

	spans := make([]semanticSpan, 0, len(file.Tokens))
	for i := range file.Tokens {
		cls := classes[i]
		if !cls.active {
			continue
		}
		spans = appendTokenSpans(spans, file.Source, &file.Tokens[i], cls)
	}
	return spans
}

func classifyLexerToken(tok *dmlast.Token) tokenClass {
	if tok == nil || tok.Kind <= dmlast.TokenEOF {
		return tokenClass{}
	}

	switch tok.Kind {
	case dmlast.TokenWhitespace,
		dmlast.TokenCCodeBlock,
		dmlast.TokenUnderscore,
		dmlast.TokenLparen,
		dmlast.TokenRparen,
		dmlast.TokenLbrace,
		dmlast.TokenLbraceNew,
		dmlast.TokenRbrace,
		dmlast.TokenLbrack,
		dmlast.TokenRbrack,
		dmlast.TokenSemi,
		dmlast.TokenComma,
		dmlast.TokenDot:
		return tokenClass{}

	case dmlast.TokenCommentLine, dmlast.TokenCommentBlock:
		return tokenClass{tokenType: semTokComment, active: true}

	case dmlast.TokenStringLiteral, dmlast.TokenCharLiteral:
		return tokenClass{tokenType: semTokString, active: true}

	case dmlast.TokenThis:
		return tokenClass{
			tokenType: semTokVariable,
			modifiers: semModDefaultLibrary,
			active:    true,
		}

	case dmlast.TokenIdentifier:
		switch {
		case tok.Text == "true" || tok.Text == "false" || tok.Text == "NULL":
			return tokenClass{tokenType: semTokKeyword, active: true}
		case tok.Text == "parent" || tok.Text == "dev":
			return tokenClass{
				tokenType: semTokVariable,
				modifiers: semModDefaultLibrary,
				active:    true,
			}
		case dmlast.IsBuiltinTypeName(tok.Text):
			return tokenClass{
				tokenType: semTokType,
				modifiers: semModDefaultLibrary,
				active:    true,
			}
		default:
			return tokenClass{}
		}
	}

	switch {
	case tok.Kind.IsNumber():
		return tokenClass{tokenType: semTokNumber, active: true}
	case tok.Kind.IsModifier():
		return tokenClass{tokenType: semTokModifier, active: true}
	case tok.Kind.IsBuiltinType():
		return tokenClass{
			tokenType: semTokType,
			modifiers: semModDefaultLibrary,
			active:    true,
		}
	case tok.Kind.IsKeyword():
		return tokenClass{tokenType: semTokKeyword, active: true}
	case tok.Kind.IsOperator():
		return tokenClass{tokenType: semTokOperator, active: true}
	default:
		return tokenClass{}
	}
}

func appendTokenSpans(
	spans []semanticSpan,
	src *dmlast.Source,
	tok *dmlast.Token,
	cls tokenClass,
) []semanticSpan {
	if tok.Line <= 0 || !tok.Span.IsValid() || tok.Text == "" {
		return spans
	}

	baseLine, firstCol := src.UTF16Pos(tok.Span.Start)
	isComment := cls.tokenType == semTokComment

	if !strings.Contains(tok.Text, "\n") {
		seg := strings.TrimRight(tok.Text, "\r")
		if isComment {
			seg = strings.TrimRight(seg, " \t")
		}
		if segLen := dmlast.UTF16Len(seg); segLen > 0 {
			spans = append(spans, semanticSpan{
				line:      baseLine,
				startChar: firstCol,
				length:    segLen,
				tokenType: cls.tokenType,
				modifiers: cls.modifiers,
			})
		}
		return spans
	}

	lines := strings.Split(tok.Text, "\n")
	for i, rawLine := range lines {
		seg := strings.TrimRight(rawLine, "\r")
		if isComment {
			seg = strings.TrimRight(seg, " \t")
		}
		segLen := dmlast.UTF16Len(seg)
		if segLen == 0 {
			continue
		}
		col := uint32(0)
		if i == 0 {
			col = firstCol
		}
		spans = append(spans, semanticSpan{
			line:      baseLine + uint32(i), //nolint:gosec // i >= 0
			startChar: col,
			length:    segLen,
			tokenType: cls.tokenType,
			modifiers: cls.modifiers,
		})
	}
	return spans
}

func filterSpansInRange(
	spans []semanticSpan,
	rng protocol.Range,
) []semanticSpan {
	var out []semanticSpan
	for _, sp := range spans {
		spStart := protocol.Position{Line: sp.line, Character: sp.startChar}
		spEnd := protocol.Position{
			Line:      sp.line,
			Character: sp.startChar + sp.length,
		}
		if positionLess(rng.Start, spEnd) && positionLess(spStart, rng.End) {
			out = append(out, sp)
		}
	}
	return out
}

func positionLess(a, b protocol.Position) bool {
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Character < b.Character
}

func encodeSemanticSpans(spans []semanticSpan) []uint32 {
	data := make([]uint32, 0, len(spans)*5)
	var prevLine uint32
	var prevChar uint32
	hasPrev := false

	for _, sp := range spans {
		if sp.length == 0 {
			continue
		}
		if hasPrev {
			if sp.line < prevLine {
				continue
			}
			if sp.line == prevLine && sp.startChar < prevChar {
				continue
			}
		}
		deltaLine := sp.line - prevLine
		deltaStart := sp.startChar
		if deltaLine == 0 && hasPrev {
			deltaStart = sp.startChar - prevChar
		}
		data = append(
			data,
			deltaLine,
			deltaStart,
			sp.length,
			sp.tokenType,
			sp.modifiers,
		)
		prevLine = sp.line
		prevChar = sp.startChar
		hasPrev = true
	}
	return data
}

type semanticTokenCollector struct {
	src     *dmlast.Source
	tokens  []dmlast.Token
	classes []tokenClass
	syms    *FileSymbols
	stack   []dmlast.Node
}

func (c *semanticTokenCollector) tokenAt(tokIdx int) *dmlast.Token {
	if tokIdx < 0 || tokIdx >= len(c.tokens) {
		return nil
	}
	return &c.tokens[tokIdx]
}

func (c *semanticTokenCollector) setTokenClass(
	tokIdx int,
	tokenType uint32,
	modifiers uint32,
) {
	if tokIdx < 0 || tokIdx >= len(c.classes) {
		return
	}
	c.classes[tokIdx] = tokenClass{
		tokenType: tokenType,
		modifiers: modifiers,
		active:    true,
	}
}

func (c *semanticTokenCollector) setIdentClass(
	id *dmlast.Ident,
	tokenType uint32,
	modifiers uint32,
) {
	if id == nil {
		return
	}
	c.setTokenClass(id.TokIdx, tokenType, modifiers)
}

func (c *semanticTokenCollector) clearToken(tokIdx int) {
	if tokIdx < 0 || tokIdx >= len(c.classes) {
		return
	}
	c.classes[tokIdx] = tokenClass{}
}

func (c *semanticTokenCollector) isActiveToken(tokIdx int) bool {
	if tokIdx < 0 || tokIdx >= len(c.classes) {
		return false
	}
	return c.classes[tokIdx].active
}

func (c *semanticTokenCollector) isIdentifierToken(tokIdx int) bool {
	tok := c.tokenAt(tokIdx)
	return tok != nil && tok.Kind == dmlast.TokenIdentifier
}

func (c *semanticTokenCollector) posForSpan(sp dmlast.Span) protocol.Position {
	if c.src == nil || !sp.IsValid() {
		return protocol.Position{}
	}
	line0, char0 := c.src.UTF16Pos(sp.Start)
	return protocol.Position{Line: line0, Character: char0}
}

func (c *semanticTokenCollector) enter(node dmlast.Node) bool {
	if id, ok := node.(*dmlast.Ident); ok {
		if tok := c.tokenAt(id.TokIdx); tok != nil {
			if tok.Kind != dmlast.TokenIdentifier ||
				dmlast.IsBuiltinTypeName(tok.Text) {
				c.clearToken(id.TokIdx)
			}
		}
	}
	c.stack = append(c.stack, node)
	return true
}

func (c *semanticTokenCollector) parentNode() dmlast.Node {
	if len(c.stack) == 0 {
		return nil
	}
	return c.stack[len(c.stack)-1]
}

func (c *semanticTokenCollector) exit(node dmlast.Node) {
	if len(c.stack) > 0 {
		c.stack = c.stack[:len(c.stack)-1]
	}
	parent := c.parentNode()

	switch n := node.(type) {
	case *dmlast.ProvisionalDecl:
		for _, id := range n.Features {
			c.setIdentClass(id, semTokProperty, 0)
		}
	case *dmlast.DeviceDecl:
		c.setIdentClass(n.Name, semTokClass, semModDefinition)
	case *dmlast.BitorderDecl:
		c.setTokenClass(n.EndianTokIdx, semTokKeyword, 0)
	case *dmlast.TemplateDecl:
		c.setIdentClass(n.Name, semTokInterface, semModDefinition)
		c.classifyTemplateRefs(n.Templates)
	case *dmlast.ObjectDecl:
		c.setIdentClass(n.Name, semTokClass, semModDefinition)
		c.classifyTemplateRefs(n.Templates)
	case *dmlast.IsTemplateDecl:
		c.classifyTemplateRefs(n.Templates)
	case *dmlast.InEachDecl:
		c.classifyTemplateRefs(n.Templates)
	case *dmlast.ParamDecl:
		if n.Name != nil {
			mods := semModDeclaration
			if n.IsDefinition() {
				mods = semModDefinition
			}
			c.setIdentClass(n.Name, semTokProperty, mods)
		}
	case *dmlast.MethodDecl:
		c.classifyMethod(n)
	case *dmlast.VarDecl:
		c.classifyVarDecl(n)
	case *dmlast.ConstantDecl:
		c.setIdentClass(
			n.Name,
			semTokEnumMember,
			semModDefinition|semModReadonly,
		)
	case *dmlast.LogGroupDecl:
		c.setIdentClass(n.Name, semTokEnumMember, semModDefinition)
	case *dmlast.TypedefDecl:
		if n.Var != nil && n.Var.Name != nil && !n.Var.Name.IsPlaceholder() {
			tokType := semTokType
			if dmlast.IsCompositeType(n.Var.Type) {
				tokType = semTokStruct
			}
			c.setIdentClass(n.Var.Name, tokType, semModDefinition)
		}
	case *dmlast.ExternDecl:
		c.classifyExternDecl(n)
	case *dmlast.HookDecl:
		if n.Name != nil {
			c.setIdentClass(n.Name, semTokEvent, semModDeclaration)
		}
		c.classifyParamFields(n.Params)
	case *dmlast.FuncType:
		c.classifyParamFields(n.Params)
	case *dmlast.HookType:
		c.classifyParamFields(n.Params)
	case *dmlast.StructType:
		if n.Tag != nil {
			var mods uint32
			if n.HasBody {
				mods = semModDefinition
			}
			c.setIdentClass(n.Tag, semTokStruct, mods)
		}
		c.classifyMemberFields(n.Fields)
	case *dmlast.UnionType:
		if n.Tag != nil {
			var mods uint32
			if n.HasBody {
				mods = semModDefinition
			}
			c.setIdentClass(n.Tag, semTokStruct, mods)
		}
		c.classifyMemberFields(n.Fields)
	case *dmlast.LayoutType:
		c.classifyMemberFields(n.Fields)
	case *dmlast.BitfieldsType:
		c.classifyMemberFields(n.Fields)
	case *dmlast.SequenceType:
		c.setIdentClass(n.Template, semTokInterface, 0)
	case *dmlast.NamedType:
		c.classifyNamedType(n)
	case *dmlast.ArrayDim:
		if n.Index != nil && !n.Index.IsPlaceholder() {
			c.setIdentClass(n.Index, semTokVariable, semModDefinition)
		}
	case *dmlast.ForeachStmt:
		if n.Var != nil && !n.Var.IsPlaceholder() {
			c.setIdentClass(n.Var, semTokVariable, semModDefinition)
		}
	case *dmlast.SelectStmt:
		if n.Var != nil && !n.Var.IsPlaceholder() {
			c.setIdentClass(n.Var, semTokVariable, semModDefinition)
		}
	case *dmlast.AfterStmt:
		if n.HasArrow {
			for _, id := range n.HookArgs {
				if id != nil && !id.IsPlaceholder() {
					c.setIdentClass(id, semTokParameter, semModDeclaration)
				}
			}
		} else if n.UnitTokIdx >= 0 {
			c.setTokenClass(n.UnitTokIdx, semTokKeyword, 0)
		}
	case *dmlast.GotoStmt:
		c.setIdentClass(n.Label, semTokLabel, 0)
	case *dmlast.LogStmt:
		if n.KindIsIdent && n.KindTokIdx >= 0 {
			c.setTokenClass(n.KindTokIdx, semTokKeyword, 0)
		}
		if id, ok := n.Group.(*dmlast.Ident); ok &&
			!c.isActiveToken(id.TokIdx) {
			c.setIdentClass(id, semTokEnumMember, 0)
		}
	case *dmlast.DesignatedInit:
		c.setIdentClass(n.Field, semTokProperty, 0)
	case *dmlast.EachExpr:
		c.setIdentClass(n.Template, semTokInterface, 0)
	case *dmlast.BitSliceExpr:
		c.setIdentClass(n.Endian, semTokKeyword, 0)
		if !isPostfixChild(parent, n) {
			c.resolveExprTokens(n, false, true)
		}
	case *dmlast.MemberExpr, *dmlast.IndexExpr, *dmlast.CallExpr,
		*dmlast.NewExpr:
		if !isPostfixChild(parent, n.(dmlast.Expr)) {
			c.resolveExprTokens(n.(dmlast.Expr), false, true)
		}
	case *dmlast.UnaryExpr:
		if n.IsPostfix && !isPostfixChild(parent, n) {
			c.resolveExprTokens(n, false, true)
		}
	case *dmlast.Ident:
		if isValueIdent(parent, n) && !isPostfixChild(parent, n) {
			c.resolveExprTokens(n, false, true)
		}
	}
}

func (c *semanticTokenCollector) classifyTemplateRefs(refs []*dmlast.Ident) {
	for _, ref := range refs {
		c.setIdentClass(ref, semTokInterface, 0)
	}
}

func (c *semanticTokenCollector) classifyParamFields(
	fields []*dmlast.FieldVar,
) {
	for _, fv := range fields {
		if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() {
			continue
		}
		mods := semModDeclaration
		if fv.IsConst {
			mods |= semModReadonly
		}
		c.setIdentClass(fv.Name, semTokParameter, mods)
	}
}

func (c *semanticTokenCollector) classifyMemberFields(
	fields []*dmlast.FieldVar,
) {
	for _, fv := range fields {
		if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() {
			continue
		}
		mods := semModDeclaration
		if fv.IsConst {
			mods |= semModReadonly
		}
		c.setIdentClass(fv.Name, semTokProperty, mods)
	}
}

func (c *semanticTokenCollector) classifyMethod(n *dmlast.MethodDecl) {
	if n.Name != nil {
		if n.Body == nil {
			mods := semModDeclaration
			if n.Qualifiers.Shared {
				mods |= semModAbstract
			}
			c.setIdentClass(n.Name, semTokMethod, mods)
		} else {
			c.setIdentClass(n.Name, semTokMethod, semModDefinition)
		}
	}
	classifyParamVar := func(pv *dmlast.ParamVar) {
		if pv == nil || pv.Name == nil || pv.Name.IsPlaceholder() {
			return
		}
		mods := semModDeclaration
		if pv.IsConst {
			mods |= semModReadonly
		}
		c.setIdentClass(pv.Name, semTokParameter, mods)
	}
	for _, p := range n.Params {
		classifyParamVar(p)
	}
	for _, r := range n.Results {
		classifyParamVar(r)
	}
}

func (c *semanticTokenCollector) classifyVarDecl(n *dmlast.VarDecl) {
	isStatic := n.Storage == dmlast.StorageSession ||
		n.Storage == dmlast.StorageSaved ||
		n.Storage == dmlast.StorageStatic
	isDef := n.Init != nil

	for _, fv := range n.Vars {
		if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() {
			continue
		}
		mods := semModDeclaration
		if isDef {
			mods = semModDefinition
		}
		if isStatic {
			mods |= semModStatic
		}
		if fv.IsConst && !fv.IsFunc {
			mods |= semModReadonly
		}
		tokType := semTokVariable
		if fv.IsFunc {
			tokType = semTokFunction
		}
		c.setIdentClass(fv.Name, tokType, mods)
	}
}

func (c *semanticTokenCollector) classifyExternDecl(n *dmlast.ExternDecl) {
	fv := n.Var
	if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() {
		return
	}
	if n.IsTypedef {
		tokType := semTokType
		if dmlast.IsCompositeType(fv.Type) {
			tokType = semTokStruct
		}
		c.setIdentClass(fv.Name, tokType, semModDeclaration)
		return
	}
	tokType := semTokVariable
	if fv.IsFunc {
		tokType = semTokFunction
	}
	mods := semModDeclaration
	if fv.IsConst && !fv.IsFunc {
		mods |= semModReadonly
	}
	c.setIdentClass(fv.Name, tokType, mods)
}

func (c *semanticTokenCollector) classifyNamedType(n *dmlast.NamedType) {
	if n.SignTokIdx >= 0 &&
		(n.Name == nil || c.isIdentifierToken(n.Name.TokIdx)) {
		c.setTokenClass(n.SignTokIdx, semTokType, semModDefaultLibrary)
	}
	if n.Name == nil {
		return
	}
	tok := c.tokenAt(n.Name.TokIdx)
	if tok == nil {
		return
	}
	if tok.Kind.IsBuiltinType() || tok.Kind == dmlast.TokenSigned ||
		tok.Kind == dmlast.TokenUnsigned {
		c.setTokenClass(n.Name.TokIdx, semTokType, semModDefaultLibrary)
		return
	}
	if tok.Kind == dmlast.TokenRegister {
		c.setTokenClass(n.Name.TokIdx, semTokType, 0)
		return
	}
	if tok.Kind != dmlast.TokenIdentifier {
		return
	}
	if dmlast.IsBuiltinTypeName(n.Name.Name) {
		c.setTokenClass(n.Name.TokIdx, semTokType, semModDefaultLibrary)
		return
	}
	sym := lookupLocalTypeSymbol(
		n.Name.Name,
		c.posForSpan(tok.Span),
		c.syms,
	)
	if sym != nil && sym.Kind == SymbolKindStruct {
		c.setTokenClass(n.Name.TokIdx, semTokStruct, 0)
		return
	}
	c.setTokenClass(n.Name.TokIdx, semTokType, 0)
}

func isPostfixChild(parent dmlast.Node, child dmlast.Expr) bool {
	if parent == nil || child == nil {
		return false
	}
	switch p := parent.(type) {
	case *dmlast.MemberExpr:
		return p.X == child
	case *dmlast.IndexExpr:
		return p.X == child
	case *dmlast.BitSliceExpr:
		return p.X == child
	case *dmlast.CallExpr:
		return p.Fun == child
	case *dmlast.UnaryExpr:
		return p.IsPostfix && p.X == child
	default:
		return false
	}
}

func isValueIdent(parent dmlast.Node, id *dmlast.Ident) bool {
	if parent == nil || id == nil {
		return false
	}
	switch p := parent.(type) {
	case *dmlast.ProvisionalDecl,
		*dmlast.DeviceDecl,
		*dmlast.TemplateDecl,
		*dmlast.InEachDecl,
		*dmlast.IsTemplateDecl,
		*dmlast.MethodDecl,
		*dmlast.LogGroupDecl,
		*dmlast.ParamVar,
		*dmlast.StructType,
		*dmlast.UnionType,
		*dmlast.SequenceType,
		*dmlast.NamedType,
		*dmlast.GotoStmt:
		return false
	case *dmlast.ArrayDim:
		return p.Bound == id
	case *dmlast.ObjectDecl:
		return p.Size == id || p.Offset == id || p.Desc == id
	case *dmlast.ParamDecl:
		return p.Value == id
	case *dmlast.HookDecl:
		return p.Name != id
	case *dmlast.ConstantDecl:
		return p.Value == id
	case *dmlast.FieldVar:
		return p.BitWidth == id
	case *dmlast.ForeachStmt:
		return p.Iter == id
	case *dmlast.SelectStmt:
		return p.Iter == id || p.Where == id
	case *dmlast.AfterStmt:
		return p.Delay == id || p.Call == id
	case *dmlast.MemberExpr:
		return p.X == id
	case *dmlast.BitSliceExpr:
		return p.Endian != id
	case *dmlast.EachExpr:
		return p.In == id
	case *dmlast.DesignatedInit:
		return p.Value == id
	default:
		return true
	}
}

func (c *semanticTokenCollector) resolveExprTokens(
	expr dmlast.Expr,
	isCall bool,
	applyTokens bool,
) *Symbol {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *dmlast.Ident:
		return c.resolveIdentRoot(e, isCall, applyTokens)
	case *dmlast.KeywordExpr:
		if e.Kind == dmlast.TokenThis {
			var enclosingScope *Scope
			if c.syms != nil && c.syms.GlobalScope != nil {
				enclosingScope = c.syms.GlobalScope.EnclosingScope(
					c.posForSpan(e.NodeSpan),
				)
			}
			return findEnclosingObject(enclosingScope, c.syms)
		}
		return nil
	case *dmlast.ParenExpr:
		return c.resolveExprTokens(e.X, false, false)
	case *dmlast.MemberExpr:
		baseSym := c.resolveExprTokens(e.X, false, applyTokens)
		return c.resolveMemberNode(baseSym, e, isCall, applyTokens)
	case *dmlast.IndexExpr:
		// Array indexing preserves element/object symbol type.
		return c.resolveExprTokens(e.X, false, applyTokens)
	case *dmlast.BitSliceExpr:
		c.resolveExprTokens(e.X, false, applyTokens)
		return nil
	case *dmlast.CallExpr:
		c.resolveExprTokens(e.Fun, true, applyTokens)
		return nil
	case *dmlast.UnaryExpr:
		if e.IsPostfix {
			c.resolveExprTokens(e.X, false, applyTokens)
		}
		return nil
	default:
		return nil
	}
}

func (c *semanticTokenCollector) resolveIdentRoot(
	id *dmlast.Ident,
	isCall bool,
	applyTokens bool,
) *Symbol {
	if id == nil {
		return nil
	}
	pos := c.posForSpan(id.NodeSpan)
	var enclosingScope *Scope
	if c.syms != nil && c.syms.GlobalScope != nil {
		enclosingScope = c.syms.GlobalScope.EnclosingScope(pos)
	}

	name := id.Name
	sym := lookupLocalSymbol(name, enclosingScope, c.syms)
	if sym != nil {
		if applyTokens {
			tokType, mods := classifySymbolRef(sym)
			c.setIdentClass(id, tokType, mods)
		}
		return sym
	}
	if name == "dev" {
		if applyTokens {
			c.setIdentClass(id, semTokVariable, semModDefaultLibrary)
		}
		if c.syms != nil {
			return c.syms.DeviceOrGlobalSymbol()
		}
		return nil
	}
	if name == "parent" {
		if applyTokens {
			c.setIdentClass(id, semTokVariable, semModDefaultLibrary)
		}
		if enc := findEnclosingObject(enclosingScope, c.syms); enc != nil {
			return enc.Parent
		}
		return nil
	}
	if c.isIdentifierToken(id.TokIdx) &&
		(name == "true" || name == "false" || name == "NULL") {
		if applyTokens {
			c.setIdentClass(id, semTokKeyword, 0)
		}
		return nil
	}
	if applyTokens && isCall {
		c.setIdentClass(id, semTokFunction, 0)
	}
	return nil
}

func (c *semanticTokenCollector) resolveMemberNode(
	curSym *Symbol,
	e *dmlast.MemberExpr,
	isCall bool,
	applyTokens bool,
) *Symbol {
	if e == nil || e.MemberKeyword != 0 || e.Member == nil {
		return nil
	}
	var memSym *Symbol
	if curSym != nil {
		memSym = lookupLocalMember(curSym, e.Member.Name, c.syms)
	}
	if memSym != nil {
		if applyTokens {
			tokType, mods := classifySymbolRef(memSym)
			c.setIdentClass(e.Member, tokType, mods)
		}
		return memSym
	}
	if applyTokens {
		if isCall {
			c.setIdentClass(e.Member, semTokMethod, 0)
		} else {
			c.setIdentClass(e.Member, semTokProperty, 0)
		}
	}
	return nil
}

func classifySymbolRef(sym *Symbol) (uint32, uint32) {
	switch sym.Kind {
	case SymbolKindTemplate:
		return semTokInterface, 0
	case SymbolKindObject:
		return semTokClass, 0
	case SymbolKindParam:
		return semTokProperty, 0
	case SymbolKindMethod:
		return semTokMethod, 0
	case SymbolKindParameter:
		var mods uint32
		if sym.IsConst {
			mods |= semModReadonly
		}
		return semTokParameter, mods
	case SymbolKindVariable:
		tokType := semTokVariable
		if sym.IsFunc {
			tokType = semTokFunction
		}
		var mods uint32
		if sym.IsStatic {
			mods |= semModStatic
		}
		if sym.IsConst && !sym.IsFunc {
			mods |= semModReadonly
		}
		return tokType, mods
	case SymbolKindSession, SymbolKindSaved:
		tokType := semTokVariable
		if sym.IsFunc {
			tokType = semTokFunction
		}
		mods := semModStatic
		if sym.IsConst && !sym.IsFunc {
			mods |= semModReadonly
		}
		return tokType, mods
	case SymbolKindConstant:
		return semTokEnumMember, semModReadonly
	case SymbolKindLogGroup:
		return semTokEnumMember, 0
	case SymbolKindHook:
		return semTokEvent, 0
	case SymbolKindStruct:
		return semTokStruct, 0
	case SymbolKindTypedef:
		return semTokType, 0
	case SymbolKindExtern:
		tokType := semTokVariable
		if sym.IsFunc {
			tokType = semTokFunction
		}
		var mods uint32
		if sym.IsConst && !sym.IsFunc {
			mods |= semModReadonly
		}
		return tokType, mods
	default:
		return semTokVariable, 0
	}
}

func findEnclosingObject(scope *Scope, syms *FileSymbols) *Symbol {
	for s := scope; s != nil; s = s.Parent {
		if s.Kind == ScopeObject && s.Owner != nil {
			return s.Owner
		}
	}
	if syms != nil {
		return syms.DeviceOrGlobalSymbol()
	}
	return nil
}

func lookupLocalTypeSymbol(
	name string,
	pos protocol.Position,
	syms *FileSymbols,
) *Symbol {
	if syms == nil || syms.GlobalScope == nil || name == "" {
		return nil
	}
	for s := syms.GlobalScope.EnclosingScope(pos); s != nil; s = s.Parent {
		if sym, ok := s.Symbols[name]; ok {
			if sym.Kind == SymbolKindStruct || sym.Kind == SymbolKindTypedef {
				return sym
			}
		}
	}
	return nil
}

func lookupLocalSymbol(
	name string,
	scope *Scope,
	syms *FileSymbols,
) *Symbol {
	if syms == nil || name == "" {
		return nil
	}
	for s := scope; s != nil; s = s.Parent {
		if sym, ok := s.Symbols[name]; ok {
			return sym
		}
		if s.Kind == ScopeObject && s.Owner != nil {
			visited := make(map[string]bool)
			if sym := lookupLocalTemplates(
				s.Owner.Templates,
				name,
				syms,
				visited,
			); sym != nil {
				return sym
			}
		}
	}
	if syms.DeviceSymbol != nil {
		if sym, ok := syms.DeviceSymbol.Children[name]; ok {
			return sym
		}
		visited := make(map[string]bool)
		if sym := lookupLocalTemplates(
			syms.DeviceTemplates,
			name,
			syms,
			visited,
		); sym != nil {
			return sym
		}
	} else if len(syms.DeviceTemplates) > 0 {
		visited := make(map[string]bool)
		if sym := lookupLocalTemplates(
			syms.DeviceTemplates,
			name,
			syms,
			visited,
		); sym != nil {
			return sym
		}
	}
	return nil
}

func lookupLocalMember(
	sym *Symbol,
	member string,
	syms *FileSymbols,
) *Symbol {
	if sym == nil || member == "" {
		return nil
	}
	if child, ok := sym.Children[member]; ok {
		return child
	}
	if len(sym.Templates) > 0 && syms != nil {
		visited := make(map[string]bool)
		if child := lookupLocalTemplates(
			sym.Templates,
			member,
			syms,
			visited,
		); child != nil {
			return child
		}
	}
	return nil
}

func lookupLocalTemplates(
	templates []string,
	member string,
	syms *FileSymbols,
	visited map[string]bool,
) *Symbol {
	if syms == nil || syms.GlobalScope == nil {
		return nil
	}
	for _, tplName := range templates {
		if visited[tplName] {
			continue
		}
		visited[tplName] = true
		tplSym, ok := syms.GlobalScope.Symbols[tplName]
		if !ok || tplSym.Kind != SymbolKindTemplate {
			continue
		}
		if child, ok := tplSym.Children[member]; ok {
			return child
		}
		if child := lookupLocalTemplates(
			tplSym.Templates,
			member,
			syms,
			visited,
		); child != nil {
			return child
		}
	}
	return nil
}
