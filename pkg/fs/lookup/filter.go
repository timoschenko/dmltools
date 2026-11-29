// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lookup

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/timoschenko/dmltools/pkg/fs"
)

// Filter evaluates path inclusion and exclusion rules.
type Filter interface {
	IsForceExcluded(relPath string, isDir bool) bool
	IsForceExcludedRaw(rawPath string) bool
	MatchExclude(relPath string, isDir bool) string
	IsIncluded(relPath string) bool
	HasInclude() bool
}

type regexFilter struct {
	include       *regexp.Regexp
	exclude       *regexp.Regexp
	extendExclude *regexp.Regexp
	forceExclude  *regexp.Regexp
}

// NewFilter creates a standalone [Filter] compiled from regular-expression options.
func NewFilter(opts ...Option) (Filter, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return newFilterFromConfig(&cfg.filterCfg)
}

func compileMaybeVerbose(pattern string) (*regexp.Regexp, error) {
	if strings.Contains(pattern, "\n") {
		pattern = stripVerboseRegex(pattern)
	}
	return regexp.Compile(pattern)
}

func isASCIIWhitespace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\f', '\v':
		return true
	default:
		return false
	}
}

func posixCharClassEnd(pattern string, start int) int {
	if start+3 >= len(pattern) || pattern[start] != '[' ||
		pattern[start+1] != ':' {
		return -1
	}
	i := start + 2
	if pattern[i] == '^' {
		i++
	}
	nameStart := i
	for i < len(pattern) &&
		((pattern[i] >= 'a' && pattern[i] <= 'z') ||
			(pattern[i] >= 'A' && pattern[i] <= 'Z')) {
		i++
	}
	if i == nameStart || i+1 >= len(pattern) || pattern[i] != ':' ||
		pattern[i+1] != ']' {
		return -1
	}
	return i + 1
}

func stripVerboseRegex(pattern string) string {
	var b strings.Builder
	b.Grow(len(pattern))
	inCharClass := false
	charClassPos := 0

	for i := 0; i < len(pattern); i++ {
		ch := pattern[i]
		if inCharClass {
			if ch == '\\' {
				b.WriteByte(ch)
				if i+1 < len(pattern) {
					i++
					b.WriteByte(pattern[i])
				}
				charClassPos = 2
				continue
			}
			if end := posixCharClassEnd(pattern, i); end >= 0 {
				b.WriteString(pattern[i : end+1])
				i = end
				charClassPos = 2
				continue
			}
			b.WriteByte(ch)
			if ch == '^' && charClassPos == 0 {
				charClassPos = 1
				continue
			}
			if ch == ']' && charClassPos == 2 {
				inCharClass = false
			}
			charClassPos = 2
			continue
		}

		switch ch {
		case '\\':
			b.WriteByte(ch)
			if i+1 < len(pattern) {
				i++
				b.WriteByte(pattern[i])
			}
		case '[':
			b.WriteByte(ch)
			inCharClass = true
			charClassPos = 0
		case '#':
			for i+1 < len(pattern) && pattern[i+1] != '\n' {
				i++
			}
		default:
			if !isASCIIWhitespace(ch) {
				b.WriteByte(ch)
			}
		}
	}
	return b.String()
}

func newFilterFromConfig(cfg *filterConfig) (*regexFilter, error) {
	var err error
	var incRe, excRe, extRe, forceRe *regexp.Regexp

	if cfg.includePattern != "" {
		incRe, err = compileMaybeVerbose(cfg.includePattern)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid regular expression for %s: %w",
				FilterInclude,
				err,
			)
		}
	}
	if cfg.excludePattern != "" {
		excRe, err = compileMaybeVerbose(cfg.excludePattern)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid regular expression for %s: %w",
				FilterExclude,
				err,
			)
		}
	}
	if cfg.extendExcludePattern != "" {
		extRe, err = compileMaybeVerbose(cfg.extendExcludePattern)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid regular expression for %s: %w",
				FilterExtendExclude,
				err,
			)
		}
	}
	if cfg.forceExcludePattern != "" {
		forceRe, err = compileMaybeVerbose(cfg.forceExcludePattern)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid regular expression for %s: %w",
				FilterForceExclude,
				err,
			)
		}
	}

	return &regexFilter{
		include:       incRe,
		exclude:       excRe,
		extendExclude: extRe,
		forceExclude:  forceRe,
	}, nil
}

func (f *regexFilter) HasInclude() bool {
	return f.include != nil
}

func matchesNonEmpty(re *regexp.Regexp, s string) bool {
	if re == nil {
		return false
	}
	loc := re.FindStringIndex(s)
	return loc != nil && loc[1] > loc[0]
}

func (f *regexFilter) IsForceExcluded(relPath string, isDir bool) bool {
	if f.forceExclude == nil {
		return false
	}
	return matchesNonEmpty(
		f.forceExclude,
		fs.NormalizeRootRelPath(relPath, isDir),
	)
}

func (f *regexFilter) IsForceExcludedRaw(rawPath string) bool {
	if f.forceExclude == nil {
		return false
	}
	return matchesNonEmpty(f.forceExclude, fs.NormalizePath(rawPath, false))
}

func (f *regexFilter) MatchExclude(relPath string, isDir bool) string {
	norm := fs.NormalizeRootRelPath(relPath, isDir)
	if matchesNonEmpty(f.exclude, norm) {
		return FilterExclude
	}
	if matchesNonEmpty(f.extendExclude, norm) {
		return FilterExtendExclude
	}
	if matchesNonEmpty(f.forceExclude, norm) {
		return FilterForceExclude
	}
	return ""
}

func (f *regexFilter) IsIncluded(relPath string) bool {
	if f.include == nil {
		return true
	}
	return f.include.MatchString(fs.NormalizeRootRelPath(relPath, false))
}
