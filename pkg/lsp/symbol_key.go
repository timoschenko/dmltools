// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

type symbolKey struct {
	URI   uri.URI
	Range protocol.Range
}

func makeSymbolKey(sym *Symbol) symbolKey {
	loc := sym.Location()
	return symbolKey{URI: loc.URI, Range: loc.Range}
}
