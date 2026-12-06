// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import "strings"

type globSpecificity struct {
	tier          int
	globstarCount int
	segments      int
	literalChars  int
	wildcardCount int
}

func computeSpecificity(
	pat string,
	anchored bool,
	stats globStats,
) globSpecificity {
	hasWildcards := stats.globstarCount > 0 || stats.wildcardCount > 0
	var tier int
	switch {
	case !anchored && (pat == "*" || pat == "**"):
		tier = 0
	case !anchored && hasWildcards:
		tier = 1
	case !anchored:
		tier = 2
	case hasWildcards:
		tier = 3
	default:
		tier = 4
	}

	segments := strings.Count(pat, "/") + 1
	return globSpecificity{
		tier:          tier,
		globstarCount: stats.globstarCount,
		segments:      segments,
		literalChars:  stats.literalChars,
		wildcardCount: stats.wildcardCount,
	}
}
