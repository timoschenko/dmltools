// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

// InEachBlock represents an `in each <templates> { ... }` block attached to an
// enclosing global or object scope.
type InEachBlock struct {
	Templates     []string
	TemplatesSpan protocol.Range
	FullRange     protocol.Range
	URI           uri.URI
	OwnerScope    *Scope
	Symbol        *Symbol
}

func inEachMatchesSet(block *InEachBlock, tmplSet map[string]struct{}) bool {
	if block == nil || len(block.Templates) == 0 {
		return false
	}
	for _, t := range block.Templates {
		if _, ok := tmplSet[t]; !ok {
			return false
		}
	}
	return true
}
