// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

type globStats struct {
	globstarCount int
	literalChars  int
	wildcardCount int
}

func buildGlobRegexp(
	pat string,
	anchored bool,
) (*regexp.Regexp, globStats, error) {
	var b strings.Builder
	var stats globStats

	if !anchored {
		b.WriteString("^(?:[^/]+/)*")
	} else {
		b.WriteByte('^')
	}

	if pat == "**" {
		b.WriteString(".*$")
		stats.globstarCount = 1
		re, err := regexp.Compile(b.String())
		return re, stats, err
	}

	i := 0
	for i < len(pat) {
		switch {
		case pat[i] == '\\':
			if i+1 >= len(pat) {
				return nil, stats, fmt.Errorf("trailing backslash")
			}
			r, size := utf8.DecodeRuneInString(pat[i+1:])
			if r == '/' {
				return nil, stats, fmt.Errorf("escaped '/' is not allowed")
			}
			b.WriteString(regexp.QuoteMeta(string(r)))
			stats.literalChars++
			i += 1 + size

		case i == 0 && strings.HasPrefix(pat[i:], "**/"):
			b.WriteString("(?:[^/]+/)*")
			stats.globstarCount++
			i += 3
			for strings.HasPrefix(pat[i:], "**/") {
				stats.globstarCount++
				i += 3
			}
			if pat[i:] == "**" {
				b.WriteString(".*")
				stats.globstarCount++
				i += 2
			}

		case strings.HasPrefix(pat[i:], "/**/"):
			b.WriteString("/(?:[^/]+/)*")
			stats.globstarCount++
			i += 4
			for strings.HasPrefix(pat[i:], "**/") {
				stats.globstarCount++
				i += 3
			}
			if pat[i:] == "**" {
				b.WriteString(".*")
				stats.globstarCount++
				i += 2
			}

		case pat[i:] == "/**":
			b.WriteString("/.*")
			stats.globstarCount++
			i += 3

		case pat[i] == '*':
			for i+1 < len(pat) && pat[i+1] == '*' {
				i++
			}
			b.WriteString("[^/]*")
			stats.wildcardCount++
			i++

		case pat[i] == '?':
			b.WriteString("[^/]")
			stats.wildcardCount++
			i++

		case pat[i] == '[':
			cls, next, err := translateGlobCharClass(pat, i)
			if err != nil {
				return nil, stats, err
			}
			b.WriteString(cls)
			stats.wildcardCount++
			i = next

		default:
			r, size := utf8.DecodeRuneInString(pat[i:])
			if r != '/' {
				stats.literalChars++
			}
			b.WriteString(regexp.QuoteMeta(string(r)))
			i += size
		}
	}

	b.WriteByte('$')
	re, err := regexp.Compile(b.String())
	return re, stats, err
}

func translateGlobCharClass(pat string, start int) (string, int, error) {
	i := start + 1
	if i >= len(pat) {
		return "", start, fmt.Errorf("unclosed character class '['")
	}

	var body strings.Builder
	negate := false
	if pat[i] == '!' || pat[i] == '^' {
		negate = true
		i++
	}

	if i < len(pat) && pat[i] == ']' {
		rest := pat[i+1:]
		slashIdx := strings.IndexByte(rest, '/')
		closeIdx := strings.IndexByte(rest, ']')
		if closeIdx < 0 || (slashIdx >= 0 && slashIdx < closeIdx) {
			return "", start, fmt.Errorf("empty character class '[]'")
		}
		body.WriteString(`\]`)
		i++
	}

	for i < len(pat) {
		ch := pat[i]
		if ch == '/' {
			return "", start, fmt.Errorf("'/' not allowed in character class")
		}
		if ch == '\\' {
			if i+1 >= len(pat) {
				return "", start, fmt.Errorf("trailing backslash in class")
			}
			r, size := utf8.DecodeRuneInString(pat[i+1:])
			if r == '/' {
				return "", start, fmt.Errorf(
					"'/' not allowed in character class",
				)
			}
			switch r {
			case '\\', ']', '-', '^', '[':
				body.WriteByte('\\')
			}
			body.WriteRune(r)
			i += 1 + size
			continue
		}
		if ch == ']' {
			if negate {
				return "[^/" + body.String() + "]", i + 1, nil
			}
			return "[" + body.String() + "]", i + 1, nil
		}
		r, size := utf8.DecodeRuneInString(pat[i:])
		if r == '[' {
			body.WriteString(`\[`)
		} else {
			body.WriteRune(r)
		}
		i += size
	}

	return "", start, fmt.Errorf("unclosed character class '['")
}
