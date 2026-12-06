// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import "go.lsp.dev/protocol"

// ScopeKind defines whether a scope is global, object, method, or block.
type ScopeKind int

const (
	ScopeGlobal ScopeKind = iota
	ScopeObject
	ScopeMethod
	ScopeBlock
)

// Scope represents a lexical or hierarchical scope in DML source.
type Scope struct {
	Kind         ScopeKind
	Owner        *Symbol
	Parent       *Scope
	Symbols      map[string]*Symbol
	Decls        map[string][]*Symbol
	Children     []*Scope
	InEachBlocks []*InEachBlock
	Range        protocol.Range
}

func positionLessOrEqual(a, b protocol.Position) bool {
	if a.Line < b.Line {
		return true
	}
	if a.Line > b.Line {
		return false
	}
	return a.Character <= b.Character
}

func rangeContains(r protocol.Range, pos protocol.Position) bool {
	return positionLessOrEqual(r.Start, pos) &&
		positionLessOrEqual(pos, r.End)
}

// EnclosingScope locates the innermost scope containing pos.
func (s *Scope) EnclosingScope(pos protocol.Position) *Scope {
	if !rangeContains(s.Range, pos) {
		return nil
	}
	for _, child := range s.Children {
		if enc := child.EnclosingScope(pos); enc != nil {
			return enc
		}
	}
	return s
}
