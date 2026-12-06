// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"slices"
	"sort"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

type targetKind int

const (
	targetNone targetKind = iota
	targetImport
	targetDecl
	targetTemplateRef
	targetTypeRef
	targetTypeExpr
	targetDesignatedField
	targetExpr
	targetIsKeyword
	targetFallbackChain
)

type cursorTarget struct {
	kind           targetKind
	imp            ImportInfo
	declSym        *Symbol
	name           string
	typeExpr       dmlast.TypeExpr
	isStructTag    bool
	designatedInit dmlast.DesignatedInit
	designatedCur  dmlast.Cursor
	expr           dmlast.Expr
	isTemplates    []dmlast.Ident
	fallbackChain  []string
	scope          *Scope
}

func isOpaqueTokenKind(kind dmlast.TokenKind) bool {
	switch kind {
	case dmlast.TokenCommentLine,
		dmlast.TokenCommentBlock,
		dmlast.TokenStringLiteral,
		dmlast.TokenCharLiteral,
		dmlast.TokenCCodeBlock:
		return true
	default:
		return false
	}
}

func isNavigableToken(tok dmlast.Token) bool {
	if tok.Kind() <= dmlast.TokenEOF || isOpaqueTokenKind(tok.Kind()) {
		return false
	}
	switch tok.Kind() {
	case dmlast.TokenIntegerLiteral,
		dmlast.TokenHexLiteral,
		dmlast.TokenBinaryLiteral,
		dmlast.TokenFloatLiteral:
		return false
	}
	text := tok.Text()
	if len(text) == 0 {
		return false
	}
	return isIdentChar(text[0])
}

func tokenAtByteOffset(
	tokens []dmlast.Token,
	offset int,
) (dmlast.Token, bool, bool) {
	idx := sort.Search(len(tokens), func(i int) bool {
		return tokens[i].Span().Start() > offset
	}) - 1
	if idx >= 0 && idx < len(tokens) {
		tok := tokens[idx]
		sp := tok.Span()
		if tok.Kind() != dmlast.TokenEOF &&
			offset >= sp.Start() && offset < sp.End() {
			if isOpaqueTokenKind(tok.Kind()) {
				return tok, false, true
			}
			if isNavigableToken(tok) {
				return tok, true, false
			}
		}
	}
	if offset > 0 {
		prevIdx := idx
		for prevIdx >= 0 && prevIdx < len(tokens) &&
			tokens[prevIdx].Span().Start() >= offset {
			prevIdx--
		}
		if prevIdx >= 0 && prevIdx < len(tokens) {
			prev := tokens[prevIdx]
			if prev.Kind() != dmlast.TokenEOF &&
				prev.Span().End() == offset &&
				isNavigableToken(prev) {
				return prev, true, false
			}
		}
	}
	return dmlast.Token{}, false, false
}

func findFallbackChain(
	wf *workspaceFile,
	pos protocol.Position,
) ([]string, bool) {
	if wf == nil || wf.AST == nil {
		return nil, false
	}
	src := wf.AST.Source()
	if src == nil {
		return nil, false
	}
	lineIdx := int(pos.Line)
	if lineIdx < 0 || lineIdx >= src.LineCount() {
		return nil, false
	}
	line := src.LineText(lineIdx + 1)
	byteCol := utf16ColToByteCol(line, pos.Character)
	return extractChainAtLineCol(line, byteCol)
}

func locateCursorTarget(
	fsCache *FsCache,
	wf *workspaceFile,
	pos protocol.Position,
) *cursorTarget {
	if wf == nil || wf.AST == nil || wf.Symbols == nil {
		return nil
	}
	for _, imp := range wf.Symbols.Imports {
		if rangeContains(imp.Range, pos) {
			return &cursorTarget{kind: targetImport, imp: imp}
		}
	}

	content := ""
	if src := wf.AST.Source(); src != nil {
		content = src.Content()
	}
	var byteOffset int
	var ok bool
	if wf.Buf != nil {
		byteOffset, ok = fsCache.byteOffsetForHash(
			wf.CanonPath,
			content,
			wf.Buf.Hash(),
			pos,
		)
	} else {
		byteOffset, ok = fsCache.ByteOffsetAt(wf.CanonPath, content, pos)
	}
	if !ok {
		return nil
	}

	tok, navigable, opaque := tokenAtByteOffset(wf.AST.Tokens(), byteOffset)
	if opaque || !navigable {
		return nil
	}

	var scope *Scope
	if wf.Symbols.GlobalScope != nil {
		scope = wf.Symbols.GlobalScope.EnclosingScope(pos)
		if scope == nil {
			scope = wf.Symbols.GlobalScope
		}
	}

	tokSpan := tok.Span()
	midOffset := tokSpan.Start() + (tokSpan.End()-tokSpan.Start())/2
	if wf.Inspector == nil {
		return nil
	}
	cur, found := wf.Inspector.Root().FindByPos(midOffset)
	_, isBad := cur.Node().(dmlast.BadNode)
	if !found || isBad {
		if wf.AST.HasSyntaxErrors() {
			if chain, ok := findFallbackChain(wf, pos); ok {
				return &cursorTarget{
					kind:          targetFallbackChain,
					fallbackChain: chain,
					scope:         scope,
				}
			}
		}
		return nil
	}

	return classifyCursorNode(wf, cur, tok, scope, pos)
}

func classifyCursorNode(
	wf *workspaceFile,
	cur dmlast.Cursor,
	tok dmlast.Token,
	scope *Scope,
	pos protocol.Position,
) *cursorTarget {
	switch node := cur.Node().(type) {
	case dmlast.Ident:
		return classifyIdentTarget(wf, cur, node, scope)

	case dmlast.KeywordExpr:
		if node.TokenKind() == dmlast.TokenThis ||
			node.TokenKind() == dmlast.TokenDefault {
			return &cursorTarget{
				kind:  targetExpr,
				expr:  node,
				scope: scope,
			}
		}
		return nil

	case dmlast.MemberExpr:
		if node.MemberKeyword() == dmlast.TokenThis ||
			node.MemberKeyword() == dmlast.TokenDefault {
			return &cursorTarget{
				kind:  targetExpr,
				expr:  node,
				scope: scope,
			}
		}
		return nil

	case dmlast.Templated:
		if tok.Kind() == dmlast.TokenIs && len(node.Templates()) > 0 {
			return &cursorTarget{
				kind:        targetIsKeyword,
				isTemplates: node.Templates(),
				scope:       scope,
			}
		}

	case dmlast.LayoutType, dmlast.BitfieldsType:
		if te, ok := node.(dmlast.TypeExpr); ok {
			return &cursorTarget{
				kind:     targetTypeExpr,
				typeExpr: te,
				scope:    scope,
			}
		}
	}

	if wf.AST.HasSyntaxErrors() {
		if chain, ok := findFallbackChain(wf, pos); ok {
			return &cursorTarget{
				kind:          targetFallbackChain,
				fallbackChain: chain,
				scope:         scope,
			}
		}
	}
	return nil
}

func classifyNonDeclIdentTarget(
	parent dmlast.Node,
	id dmlast.Ident,
	scope *Scope,
	designatedCur func() (dmlast.Cursor, bool),
) *cursorTarget {
	if _, ok := validIdentName(id); !ok {
		return nil
	}

	switch p := parent.(type) {
	case dmlast.ProvisionalDecl, dmlast.GotoStmt:
		return nil
	case dmlast.BitSliceExpr:
		if p.Endian() == id {
			return nil
		}
	case dmlast.ExportDecl:
		if p.As() == id {
			return nil
		}
	case dmlast.ArrayDim:
		if p.Index() == id {
			return nil
		}
	case dmlast.IterStmt:
		if p.Var() == id {
			return nil
		}
	case dmlast.AfterStmt:
		if slices.Contains(p.HookArgs(), id) {
			return nil
		}
	case dmlast.Templated:
		if slices.Contains(p.Templates(), id) {
			return &cursorTarget{
				kind:  targetTemplateRef,
				name:  id.Name(),
				scope: scope,
			}
		}
		if named, ok := p.(dmlast.Named); ok && named.Name() == id {
			return nil
		}
		if _, isObj := p.(dmlast.ObjectDecl); !isObj {
			return nil
		}
	case dmlast.TemplateRef:
		if p.Template() == id {
			return &cursorTarget{
				kind:  targetTemplateRef,
				name:  id.Name(),
				scope: scope,
			}
		}
	case dmlast.NamedType:
		if p.Name() == id {
			return &cursorTarget{
				kind:     targetTypeRef,
				name:     id.Name(),
				typeExpr: p,
				scope:    scope,
			}
		}
	case dmlast.TaggedType:
		if p.Tag() == id {
			if p.HasBody() {
				return nil
			}
			return &cursorTarget{
				kind:        targetTypeRef,
				name:        id.Name(),
				typeExpr:    p,
				isStructTag: true,
				scope:       scope,
			}
		}
	case dmlast.Named:
		if p.Name() == id {
			return nil
		}
	case dmlast.MemberExpr:
		if p.Member() == id {
			return &cursorTarget{
				kind:  targetExpr,
				expr:  p,
				name:  id.Name(),
				scope: scope,
			}
		}
	case dmlast.DesignatedInit:
		if p.Field() == id && designatedCur != nil {
			if dCur, ok := designatedCur(); ok {
				return &cursorTarget{
					kind:           targetDesignatedField,
					designatedInit: p,
					designatedCur:  dCur,
					name:           id.Name(),
					scope:          scope,
				}
			}
		}
	}

	return &cursorTarget{
		kind:  targetExpr,
		expr:  id,
		name:  id.Name(),
		scope: scope,
	}
}

func classifyIdentTarget(
	wf *workspaceFile,
	cur dmlast.Cursor,
	id dmlast.Ident,
	scope *Scope,
) *cursorTarget {
	if _, ok := validIdentName(id); !ok {
		return nil
	}
	r := toProtoRange(wf.AST.Source(), id.Span())
	if sym, ok := wf.Symbols.ByNameRange[r]; ok && sym != nil {
		return &cursorTarget{
			kind:    targetDecl,
			declSym: sym,
			name:    id.Name(),
			scope:   scope,
		}
	}

	parentCur, hasParent := cur.Parent()
	var parent dmlast.Node
	if hasParent {
		parent = parentCur.Node()
	}
	return classifyNonDeclIdentTarget(
		parent,
		id,
		scope,
		func() (dmlast.Cursor, bool) {
			return parentCur, hasParent
		},
	)
}
