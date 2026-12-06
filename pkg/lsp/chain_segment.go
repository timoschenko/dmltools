// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import "strings"

type chainSegment struct {
	text  string
	start int
	end   int
}

func isIdentChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') ||
		ch == '_' || ch == '$'
}

func isArrowAt(line string, idx int) bool {
	return idx >= 0 && idx+1 < len(line) &&
		line[idx] == '-' && line[idx+1] == '>'
}

func isChainCharAt(line string, idx int) bool {
	if idx < 0 || idx >= len(line) {
		return false
	}
	if isIdentChar(line[idx]) || line[idx] == '.' {
		return true
	}
	return isArrowAt(line, idx) || isArrowAt(line, idx-1)
}

func extractChainAtLineCol(line string, byteCol int) ([]string, bool) {
	if len(line) == 0 {
		return nil, false
	}

	col := min(max(byteCol, 0), len(line))
	if col > 0 &&
		(col == len(line) || !isChainCharAt(line, col)) &&
		isChainCharAt(line, col-1) {
		col--
	}

	if !isChainCharAt(line, col) {
		return nil, false
	}

	start := col
	if isArrowAt(line, col-1) {
		start = col - 1
	}
	for start > 0 {
		switch {
		case isIdentChar(line[start-1]) || line[start-1] == '.':
			start--
		case start >= 2 && isArrowAt(line, start-2):
			start -= 2
		default:
			goto doneLeft
		}
	}
doneLeft:

	end := col + 1
	if isArrowAt(line, col) {
		end = col + 2
	}
	for end < len(line) {
		switch {
		case isIdentChar(line[end]) || line[end] == '.':
			end++
		case isArrowAt(line, end):
			end += 2
		default:
			goto doneRight
		}
	}
doneRight:

	rawChain := line[start:end]
	trimmed := strings.Trim(rawChain, ".->")
	if trimmed == "" {
		return nil, false
	}

	if rawChain == "is" {
		remainder := strings.TrimLeft(line[end:], " \t(")
		idx := 0
		for idx < len(remainder) && isIdentChar(remainder[idx]) {
			idx++
		}
		if idx > 0 {
			return []string{remainder[:idx]}, true
		}
		return nil, false
	}

	var segments []chainSegment
	for i := start; i < end; {
		if isIdentChar(line[i]) {
			segStart := i
			for i < end && isIdentChar(line[i]) {
				i++
			}
			segments = append(segments, chainSegment{
				text:  line[segStart:i],
				start: segStart,
				end:   i,
			})
			continue
		}
		if isArrowAt(line, i) {
			i += 2
			continue
		}
		i++
	}

	if len(segments) == 0 {
		return nil, false
	}

	activeIdx := -1
	for i, seg := range segments {
		if col >= seg.start && col <= seg.end {
			activeIdx = i
		}
	}
	if activeIdx < 0 {
		return nil, false
	}

	result := make([]string, activeIdx+1)
	for i := range activeIdx + 1 {
		result[i] = segments[i].text
	}
	return result, true
}
