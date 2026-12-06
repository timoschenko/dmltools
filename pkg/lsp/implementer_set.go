// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

type implementerSet struct {
	templates    []*Symbol
	objects      []*Symbol
	inEachBlocks []*InEachBlock
}

func (s implementerSet) forEachContainer(fn func(*Symbol)) {
	for _, t := range s.templates {
		fn(t)
	}
	for _, obj := range s.objects {
		fn(obj)
	}
	for _, blk := range s.inEachBlocks {
		fn(blk.Symbol)
	}
}
