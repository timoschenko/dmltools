// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import "go.lsp.dev/protocol"

// ImportInfo records an import statement in a DML document.
type ImportInfo struct {
	Path  string
	Range protocol.Range
}
