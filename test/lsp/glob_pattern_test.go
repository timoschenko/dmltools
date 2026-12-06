// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/lsp"
)

func TestConfig_GlobUTF8AndCharClassEdgeCases(t *testing.T) {
	for _, raw := range []string{
		`{"dmlsp":{"include":{"//a":["/tmp"]}}}`,
		`{"dmlsp":{"include":{"common/[]":["/tmp"]}}}`,
		`{"dmlsp":{"include":{"common/[!]":["/tmp"]}}}`,
	} {
		if _, _, err := lsp.ParseSettings([]byte(raw)); err == nil {
			t.Fatalf("expected error for %s, got nil", raw)
		}
	}

	_, _, err := lsp.ParseSettings(
		[]byte(`{"dmlsp":{"include":{"common/[]":["/tmp"]}}}`),
	)
	if err == nil || !strings.Contains(err.Error(), "empty character class") {
		t.Fatalf("expected empty character class error, got %v", err)
	}

	ws := t.TempDir()
	cafeInc := filepath.Join(ws, "inc_cafe")
	dInc := filepath.Join(ws, "inc_d")
	cfg, _, err := lsp.ParseSettings([]byte(`{
		"dmlsp": {
			"include": {
				"café.dml": ["inc_cafe"],
				"[\\d].dml": ["inc_d"]
			}
		}
	}`))
	if err != nil {
		t.Fatalf("ParseSettings failed: %v", err)
	}

	if got := cfg.IncludesForFile(
		filepath.Join(ws, "sub", "café.dml"),
		ws,
	); !slices.Equal(got, []string{cafeInc}) {
		t.Fatalf("UTF-8 glob includes = %v, want [%s]", got, cafeInc)
	}
	if got := cfg.IncludesForFile(
		filepath.Join(ws, "d.dml"),
		ws,
	); !slices.Equal(got, []string{dInc}) {
		t.Fatalf("escaped char class [\\d] includes = %v, want [%s]", got, dInc)
	}
	if got := cfg.IncludesForFile(
		filepath.Join(ws, "5.dml"),
		ws,
	); len(got) != 0 {
		t.Fatalf("expected [\\d] not to match '5.dml', got %v", got)
	}
}
