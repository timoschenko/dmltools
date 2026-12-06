// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import "go.lsp.dev/protocol"

type semanticSpan struct {
	line      uint32
	startChar uint32
	length    uint32
	tokenType uint32
	modifiers uint32
}

func filterSpansInRange(
	spans []semanticSpan,
	rng protocol.Range,
) []semanticSpan {
	var out []semanticSpan
	for _, sp := range spans {
		spStart := protocol.Position{Line: sp.line, Character: sp.startChar}
		spEnd := protocol.Position{
			Line:      sp.line,
			Character: sp.startChar + sp.length,
		}
		if positionLess(rng.Start, spEnd) && positionLess(spStart, rng.End) {
			out = append(out, sp)
		}
	}
	return out
}

func positionLess(a, b protocol.Position) bool {
	if a.Line != b.Line {
		return a.Line < b.Line
	}
	return a.Character < b.Character
}

func encodeSemanticSpans(spans []semanticSpan) []uint32 {
	data := make([]uint32, 0, len(spans)*5)
	var prevLine uint32
	var prevChar uint32
	hasPrev := false

	for _, sp := range spans {
		if sp.length == 0 {
			continue
		}
		if hasPrev {
			if sp.line < prevLine {
				continue
			}
			if sp.line == prevLine && sp.startChar < prevChar {
				continue
			}
		}
		deltaLine := sp.line - prevLine
		deltaStart := sp.startChar
		if deltaLine == 0 && hasPrev {
			deltaStart = sp.startChar - prevChar
		}
		data = append(
			data,
			deltaLine,
			deltaStart,
			sp.length,
			sp.tokenType,
			sp.modifiers,
		)
		prevLine = sp.line
		prevChar = sp.startChar
		hasPrev = true
	}
	return data
}
