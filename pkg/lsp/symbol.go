// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

// SymbolKind represents the classification of a DML symbol.
type SymbolKind int

const (
	SymbolKindUnknown SymbolKind = iota
	SymbolKindTemplate
	SymbolKindMethod
	SymbolKindParam
	SymbolKindConstant
	SymbolKindTypedef
	SymbolKindObject
	SymbolKindVariable
	SymbolKindSession
	SymbolKindSaved
	SymbolKindHook
	SymbolKindExtern
	SymbolKindLogGroup
	SymbolKindParameter
	SymbolKindStruct
	SymbolKindField
)

func isDeviceMemberKind(kind SymbolKind) bool {
	switch kind {
	case SymbolKindObject,
		SymbolKindParam,
		SymbolKindMethod,
		SymbolKindSession,
		SymbolKindSaved,
		SymbolKindHook:
		return true
	default:
		return false
	}
}

// Symbol represents a declared DML symbol with location and hierarchy.
type Symbol struct {
	Name         string
	Kind         SymbolKind
	ObjectKind   dmlast.ObjectKind
	Detail       string
	Doc          string
	URI          uri.URI
	NameRange    protocol.Range
	FullRange    protocol.Range
	Parent       *Symbol
	Children     map[string]*Symbol
	Scope        *Scope
	DefScope     *Scope
	Templates    []string
	TypeExpr     dmlast.TypeExpr
	HookParams   []dmlast.FieldVar
	HookExpr     dmlast.Expr
	HookArgIndex int
	EachTemplate string
	IsConst      bool
	IsStatic     bool
	IsFunc       bool
	IsDefinition bool
	IsDefault    bool
	IsExtern     bool
	IsForward    bool
	IsDevice     bool
	IsInEach     bool
}

// Location returns the LSP Location pointing to the symbol's name range (or
// full range when no name range is present).
func (s *Symbol) Location() protocol.Location {
	if s == nil {
		return protocol.Location{}
	}
	r := s.NameRange
	if r == (protocol.Range{}) {
		r = s.FullRange
	}
	return protocol.Location{
		URI:   s.URI,
		Range: r,
	}
}

// HasSourceLocation reports whether s corresponds to an explicit source
// declaration range (as opposed to a synthetic fallback symbol).
func (s *Symbol) HasSourceLocation() bool {
	return s != nil &&
		(s.NameRange != (protocol.Range{}) || s.FullRange != (protocol.Range{}))
}

// IsLexicalLocal reports whether s is confined to a method/block lexical scope
// and cannot be referenced outside its declaring file.
func (s *Symbol) IsLexicalLocal() bool {
	if s == nil || s.DefScope == nil {
		return false
	}
	return s.DefScope.Kind == ScopeMethod || s.DefScope.Kind == ScopeBlock
}
