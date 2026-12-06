// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// Config holds compiled, immutable per-file wildcard rules for include paths
// (-I) and compile-time defines (-D). It is safe for concurrent use and nil
// receivers are treated as empty configurations.
type Config struct {
	includeRules []includeRule
	defineRules  []defineRule
	format       FormatConfig
}

// EmptyConfig returns an empty valid Config.
func EmptyConfig() *Config {
	return &Config{
		format: DefaultFormatConfig(),
	}
}

// NewConfig validates and compiles raw into an immutable Config.
func NewConfig(raw RawConfig) (*Config, error) {
	cfg := &Config{
		format: DefaultFormatConfig(),
	}

	if raw.Format != nil {
		if raw.Format.Enable != nil {
			cfg.format.Enable = *raw.Format.Enable
		}
		if raw.Format.Fast != nil {
			cfg.format.Fast = *raw.Format.Fast
		}
		if raw.Format.LineLength != nil {
			if *raw.Format.LineLength <= 0 {
				return nil, fmt.Errorf(
					"format.lineLength: must be a positive integer, got %d",
					*raw.Format.LineLength,
				)
			}
			cfg.format.LineLength = *raw.Format.LineLength
		}
	}

	if len(raw.Include) > 0 {
		cfg.includeRules = make([]includeRule, 0, len(raw.Include))
		for patStr, paths := range raw.Include {
			pat, err := compileGlob(patStr)
			if err != nil {
				return nil, fmt.Errorf("include[%q]: %w", patStr, err)
			}
			copied := make([]string, len(paths))
			for i, p := range paths {
				if err := validateIncludePath(p); err != nil {
					return nil, fmt.Errorf(
						"include[%q][%d]: %w",
						patStr,
						i,
						err,
					)
				}
				copied[i] = p
			}
			cfg.includeRules = append(cfg.includeRules, includeRule{
				pattern: pat,
				paths:   copied,
			})
		}
		slices.SortFunc(cfg.includeRules, func(a, b includeRule) int {
			return compareGlobSpecificity(a.pattern, b.pattern)
		})
	}

	if len(raw.Define) > 0 {
		cfg.defineRules = make([]defineRule, 0, len(raw.Define))
		for patStr, defs := range raw.Define {
			pat, err := compileGlob(patStr)
			if err != nil {
				return nil, fmt.Errorf("define[%q]: %w", patStr, err)
			}
			entries := make([]defineEntry, 0, len(defs))
			for name, val := range defs {
				if !isValidDefineIdent(name) {
					return nil, fmt.Errorf(
						"define[%q]: invalid identifier %q",
						patStr,
						name,
					)
				}
				entries = append(entries, defineEntry{name: name, val: val})
			}
			slices.SortFunc(entries, func(a, b defineEntry) int {
				return strings.Compare(a.name, b.name)
			})
			cfg.defineRules = append(cfg.defineRules, defineRule{
				pattern: pat,
				entries: entries,
			})
		}
		slices.SortFunc(cfg.defineRules, func(a, b defineRule) int {
			return compareGlobSpecificity(a.pattern, b.pattern)
		})
	}

	return cfg, nil
}

func validateIncludePath(p string) error {
	if strings.TrimSpace(p) == "" {
		return errors.New("include path must not be empty")
	}
	if strings.ContainsRune(p, '\x00') {
		return errors.New("include path must not contain NUL byte")
	}
	return nil
}

func isValidDefineIdent(name string) bool {
	if name == "" {
		return false
	}
	for i := range len(name) {
		ch := name[i]
		isAlpha := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') ||
			ch == '_'
		isDigit := ch >= '0' && ch <= '9'
		if i == 0 {
			if !isAlpha {
				return false
			}
			continue
		}
		if !isAlpha && !isDigit {
			return false
		}
	}
	return true
}

// IncludesForFile returns deduplicated, canonicalized include directories
// matching filePathOrURI, ordered from least-specific (global) to
// most-specific matching wildcard rule.
func (c *Config) IncludesForFile(
	filePathOrURI string,
	workspaceRoot string,
) []string {
	if c == nil || len(c.includeRules) == 0 {
		return nil
	}

	relPOSIX, wsCanon, inWorkspace, baseName := matchTargetForFile(
		filePathOrURI,
		workspaceRoot,
	)

	var out []string
	seen := make(map[string]struct{})
	for _, rule := range c.includeRules {
		if !rule.pattern.match(relPOSIX, inWorkspace, baseName) {
			continue
		}
		for _, p := range rule.paths {
			resolved := resolveConfigIncludePath(p, wsCanon)
			if _, ok := seen[resolved]; ok {
				continue
			}
			seen[resolved] = struct{}{}
			out = append(out, resolved)
		}
	}
	return out
}

func resolveConfigIncludePath(p, wsCanon string) string {
	var target string
	if filepath.IsAbs(p) || wsCanon == "" {
		target = p
	} else {
		target = filepath.Join(wsCanon, filepath.FromSlash(p))
	}
	canon, err := CanonicalPath(target)
	if err != nil {
		return filepath.Clean(target)
	}
	return canon
}

// DefinesForFile resolves all matching -D defines for filePathOrURI, merging
// from least-specific to most-specific rules (more-specific overrides
// less-specific, and DefineNull deletes an inherited define).
func (c *Config) DefinesForFile(
	filePathOrURI string,
	workspaceRoot string,
) map[string]DefineValue {
	if c == nil || len(c.defineRules) == 0 {
		return nil
	}

	relPOSIX, _, inWorkspace, baseName := matchTargetForFile(
		filePathOrURI,
		workspaceRoot,
	)

	var out map[string]DefineValue
	for _, rule := range c.defineRules {
		if !rule.pattern.match(relPOSIX, inWorkspace, baseName) {
			continue
		}
		for _, entry := range rule.entries {
			if entry.val.IsNull() {
				delete(out, entry.name)
				continue
			}
			if out == nil {
				out = make(map[string]DefineValue)
			}
			out[entry.name] = entry.val
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Format returns the configured formatting settings, or DefaultFormatConfig()
// when c is nil.
func (c *Config) Format() FormatConfig {
	if c == nil {
		return DefaultFormatConfig()
	}
	return c.format
}
