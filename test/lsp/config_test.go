// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/timoschenko/dmltools/pkg/lsp"
)

func TestConfig_WildcardMatchingAndMerging(t *testing.T) {
	ws := t.TempDir()
	globalInc := filepath.Join(ws, "inc_global")
	subInc := filepath.Join(ws, "inc_sub")
	commonInc := filepath.Join(ws, "inc_common")
	exactInc := filepath.Join(ws, "inc_exact")

	rawJSON := `{
		"dmlsp": {
			"include": {
				"*": ["` + filepath.ToSlash(globalInc) + `"],
				"common/**": ["inc_sub"],
				"common/*": ["` + filepath.ToSlash(commonInc) + `", "inc_global"],
				"common/special.dml": ["` + filepath.ToSlash(exactInc) + `"]
			},
			"define": {
				"*": {
					"common_flag": true,
					"override_me": 1,
					"to_undefine": "legacy"
				},
				"pci*": {
					"pcie_version": "6p1",
					"override_me": 2,
					"to_undefine": null,
					"pi": 3.5
				},
				"common/pci_dev.dml": {
					"override_me": 3,
					"to_undefine": "restored"
				}
			}
		}
	}`

	cfg, present, err := lsp.ParseSettings([]byte(rawJSON))
	if err != nil {
		t.Fatalf("ParseSettings failed: %v", err)
	}
	if !present || cfg == nil {
		t.Fatalf("expected present=true and non-nil cfg")
	}

	// File in common/* matches "*", "common/**", "common/*":
	// global/less-specific first, deduplicated.
	commonFile := filepath.Join(ws, "common", "dev.dml")
	gotInc := cfg.IncludesForFile(commonFile, ws)
	wantInc := []string{globalInc, subInc, commonInc}
	if !slices.Equal(gotInc, wantInc) {
		t.Fatalf(
			"IncludesForFile(%s) = %v, want %v",
			commonFile,
			gotInc,
			wantInc,
		)
	}

	// Nested file in common/sub/nested.dml matches "*" and "common/**" only
	// ("common/*" does not match subdirectories).
	nestedFile := filepath.Join(ws, "common", "sub", "nested.dml")
	gotNested := cfg.IncludesForFile(nestedFile, ws)
	wantNested := []string{globalInc, subInc}
	if !slices.Equal(gotNested, wantNested) {
		t.Fatalf(
			"IncludesForFile(%s) = %v, want %v",
			nestedFile,
			gotNested,
			wantNested,
		)
	}

	// Exact file matches all four rules.
	exactFile := filepath.Join(ws, "common", "special.dml")
	gotExact := cfg.IncludesForFile(exactFile, ws)
	wantExact := []string{globalInc, subInc, commonInc, exactInc}
	if !slices.Equal(gotExact, wantExact) {
		t.Fatalf(
			"IncludesForFile(%s) = %v, want %v",
			exactFile,
			gotExact,
			wantExact,
		)
	}

	// File outside workspace only matches unanchored patterns ("*", "pci*").
	outsideFile := filepath.Join(t.TempDir(), "pci_ext.dml")
	gotOutInc := cfg.IncludesForFile(outsideFile, ws)
	if !slices.Equal(gotOutInc, []string{globalInc}) {
		t.Fatalf(
			"IncludesForFile(outside) = %v, want %v",
			gotOutInc,
			[]string{globalInc},
		)
	}

	// Defines on sub/pci_ep.dml: "*" + "pci*" (unanchored matches basename).
	pciFile := filepath.Join(ws, "sub", "pci_ep.dml")
	defs := cfg.DefinesForFile(pciFile, ws)
	if len(defs) != 4 {
		t.Fatalf(
			"expected 4 defines for %s, got %d (%v)",
			pciFile,
			len(defs),
			defs,
		)
	}
	if b, ok := defs["common_flag"].Bool(); !ok || !b {
		t.Errorf("common_flag = %v, want true", defs["common_flag"])
	}
	if iv, ok := defs["override_me"].Int(); !ok || iv != 2 {
		t.Errorf("override_me = %v, want 2", defs["override_me"])
	}
	if s, ok := defs["pcie_version"].StringVal(); !ok || s != "6p1" {
		t.Errorf("pcie_version = %v, want 6p1", defs["pcie_version"])
	}
	if fv, ok := defs["pi"].Float(); !ok || fv != 3.5 {
		t.Errorf("pi = %v, want 3.5", defs["pi"])
	}
	if _, exists := defs["to_undefine"]; exists {
		t.Errorf("expected to_undefine to be deleted by null undefine")
	}

	// Defines on common/pci_dev.dml: "*" -> "pci*" -> "common/pci_dev.dml"
	// restores "to_undefine" and overrides "override_me" to 3.
	exactPciFile := filepath.Join(ws, "common", "pci_dev.dml")
	exactDefs := cfg.DefinesForFile(exactPciFile, ws)
	if iv, ok := exactDefs["override_me"].Int(); !ok || iv != 3 {
		t.Errorf("override_me = %v, want 3", exactDefs["override_me"])
	}
	if s, ok := exactDefs["to_undefine"].StringVal(); !ok || s != "restored" {
		t.Errorf("to_undefine = %v, want restored", exactDefs["to_undefine"])
	}
	if exactDefs["pcie_version"].DMLLiteral() != `"6p1"` {
		t.Errorf(
			"DMLLiteral = %q, want %q",
			exactDefs["pcie_version"].DMLLiteral(),
			`"6p1"`,
		)
	}
}
