// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"cmp"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

type globPattern struct {
	raw      string
	anchored bool
	regex    *regexp.Regexp
	spec     globSpecificity
}

func compileGlob(raw string) (*globPattern, error) {
	if raw == "" {
		return nil, fmt.Errorf("glob pattern must not be empty")
	}
	if strings.ContainsRune(raw, '\x00') {
		return nil, fmt.Errorf("glob pattern %q contains NUL byte", raw)
	}
	if strings.HasSuffix(raw, "/") {
		return nil, fmt.Errorf(
			"glob pattern %q must not end with '/'",
			raw,
		)
	}

	if strings.Contains(raw, "//") {
		return nil, fmt.Errorf(
			"glob pattern %q contains empty path segment '//'",
			raw,
		)
	}

	anchored := false
	pat := raw
	if strings.Contains(pat, "/") {
		anchored = true
		pat = strings.TrimPrefix(pat, "/")
		if pat == "" {
			return nil, fmt.Errorf(
				"glob pattern %q has empty body",
				raw,
			)
		}
	}

	re, stats, err := buildGlobRegexp(pat, anchored)
	if err != nil {
		return nil, fmt.Errorf("invalid glob pattern %q: %w", raw, err)
	}

	spec := computeSpecificity(pat, anchored, stats)
	return &globPattern{
		raw:      raw,
		anchored: anchored,
		regex:    re,
		spec:     spec,
	}, nil
}

func compareGlobSpecificity(a, b *globPattern) int {
	return cmp.Or(
		cmp.Compare(a.spec.tier, b.spec.tier),
		// Fewer '**' globstars is more specific.
		cmp.Compare(b.spec.globstarCount, a.spec.globstarCount),
		cmp.Compare(a.spec.segments, b.spec.segments),
		cmp.Compare(a.spec.literalChars, b.spec.literalChars),
		// Fewer wildcards is more specific.
		cmp.Compare(b.spec.wildcardCount, a.spec.wildcardCount),
		strings.Compare(a.raw, b.raw),
	)
}

func (g *globPattern) match(
	relPOSIX string,
	inWorkspace bool,
	baseName string,
) bool {
	if g == nil || g.regex == nil {
		return false
	}
	if inWorkspace {
		return g.regex.MatchString(relPOSIX)
	}
	if g.anchored || baseName == "" {
		return false
	}
	return g.regex.MatchString(baseName)
}

func matchTargetForFile(
	filePathOrURI string,
	workspaceRoot string,
) (relPOSIX, wsCanon string, inWorkspace bool, baseName string) {
	if workspaceRoot != "" {
		if canon, err := CanonicalPath(workspaceRoot); err == nil {
			wsCanon = canon
		}
	}
	if strings.TrimSpace(filePathOrURI) == "" {
		return "", wsCanon, false, ""
	}
	canonFile, err := CanonicalPath(filePathOrURI)
	if err != nil {
		return "", wsCanon, false, filepath.ToSlash(
			filepath.Base(filePathOrURI),
		)
	}
	baseName = filepath.ToSlash(filepath.Base(canonFile))

	if wsCanon != "" {
		rel, relErr := filepath.Rel(wsCanon, canonFile)
		if relErr == nil {
			relSlash := filepath.ToSlash(rel)
			if relSlash != "." &&
				relSlash != ".." &&
				!strings.HasPrefix(relSlash, "../") &&
				!filepath.IsAbs(rel) {
				return relSlash, wsCanon, true, baseName
			}
		}
	}

	return "", wsCanon, false, baseName
}
