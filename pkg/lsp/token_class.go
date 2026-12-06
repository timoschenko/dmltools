// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"strings"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

type tokenClass struct {
	tokenType uint32
	modifiers uint32
	active    bool
}

func classifyLexerToken(tok *dmlast.Token) tokenClass {
	if tok == nil || tok.Kind() <= dmlast.TokenEOF {
		return tokenClass{}
	}

	switch tok.Kind() {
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
		case tok.Text() == "true" || tok.Text() == "false" ||
			tok.Text() == "NULL":
			return tokenClass{tokenType: semTokKeyword, active: true}
		case tok.Text() == "parent" || tok.Text() == "dev":
			return tokenClass{
				tokenType: semTokVariable,
				modifiers: semModDefaultLibrary,
				active:    true,
			}
		case dmlast.IsBuiltinTypeName(tok.Text()):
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
	case tok.Kind().IsNumber():
		return tokenClass{tokenType: semTokNumber, active: true}
	case tok.Kind().IsModifier():
		return tokenClass{tokenType: semTokModifier, active: true}
	case tok.Kind().IsBuiltinType():
		return tokenClass{
			tokenType: semTokType,
			modifiers: semModDefaultLibrary,
			active:    true,
		}
	case tok.Kind().IsKeyword():
		return tokenClass{tokenType: semTokKeyword, active: true}
	case tok.Kind().IsOperator():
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
	if tok.Line() <= 0 || !tok.Span().IsValid() || tok.Text() == "" {
		return spans
	}

	baseLine, firstCol := src.UTF16Pos(tok.Span().Start())
	isComment := cls.tokenType == semTokComment

	if !strings.Contains(tok.Text(), "\n") {
		seg := strings.TrimRight(tok.Text(), "\r")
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

	lines := strings.Split(tok.Text(), "\n")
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
	case SymbolKindField:
		var mods uint32
		if sym.IsConst {
			mods |= semModReadonly
		}
		return semTokProperty, mods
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
