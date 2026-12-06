// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

// FileSymbols aggregates symbols, scopes, and imports for a single file.
type FileSymbols struct {
	URI             uri.URI
	GlobalScope     *Scope
	Imports         []ImportInfo
	DeviceSymbol    *Symbol
	DeviceTemplates []string
	ByNameRange     map[protocol.Range]*Symbol
	Templates       []*Symbol
	Objects         []*Symbol
	InEachBlocks    []*InEachBlock
	Implements      map[string][]*Symbol
}

// DeviceOrGlobalSymbol returns DeviceSymbol if present, or creates a synthetic
// device symbol representing the global scope and device templates for files
// that omit a 'device <name>;' declaration.
func (fs *FileSymbols) DeviceOrGlobalSymbol() *Symbol {
	if fs == nil {
		return nil
	}
	if fs.DeviceSymbol != nil {
		return fs.DeviceSymbol
	}
	sym := &Symbol{
		Name:      "dev",
		Kind:      SymbolKindObject,
		URI:       fs.URI,
		Children:  make(map[string]*Symbol),
		Templates: fs.DeviceTemplates,
		IsDevice:  true,
	}
	if fs.GlobalScope != nil {
		for name, s := range fs.GlobalScope.Symbols {
			if isDeviceMemberKind(s.Kind) {
				sym.Children[name] = s
			}
		}
	}
	return sym
}
