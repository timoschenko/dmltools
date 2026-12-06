// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

type effectiveTmplResult struct {
	tmplSet      map[string]struct{}
	orderedTmpls []string
	blocks       []*InEachBlock
}
