// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"testing"

	"github.com/timoschenko/dmltools/pkg/lsp"
	"go.lsp.dev/protocol"
)

func TestDiagnose_Valid(t *testing.T) {
	code := "dml 1.4;\ndevice dev;\n"
	diags, tree := lsp.Diagnose(code)

	if len(diags) != 0 {
		t.Fatalf(
			"expected 0 diagnostics for valid code, got %d: %+v",
			len(diags),
			diags,
		)
	}

	if tree == nil {
		t.Fatal("expected non-nil AST for valid code")
	}
}

func TestDiagnose_SyntaxError(t *testing.T) {
	// Missing semicolon on line 1 (0-indexed: line 1)
	code := "dml 1.4;\ndevice dev\n"
	diags, _ := lsp.Diagnose(code)

	if len(diags) == 0 {
		t.Fatal("expected diagnostics for missing semicolon, got 0")
	}

	found := false
	for _, d := range diags {
		if d.Severity == protocol.DiagnosticSeverityError {
			found = true
			if d.Range.Start.Line < 1 {
				t.Errorf(
					"expected error around line 1, got line %d",
					d.Range.Start.Line,
				)
			}
		}
	}
	if !found {
		t.Fatal("expected at least one error severity diagnostic")
	}
}

func TestDiagnose_InvalidToken(t *testing.T) {
	code := "dml 1.4;\n@@@;\n"
	diags, _ := lsp.Diagnose(code)

	if len(diags) == 0 {
		t.Fatal("expected diagnostics for invalid token '@', got 0")
	}
}

func TestDiagnose_UnimplementedVersionDml12(t *testing.T) {
	code := "dml 1.2;\ndevice dev;\n"
	diags, _ := lsp.Diagnose(code)

	if len(diags) != 1 {
		t.Fatalf(
			"expected 1 diagnostic for dml 1.2, got %d: %+v",
			len(diags),
			diags,
		)
	}

	if diags[0].Severity != protocol.DiagnosticSeverityWarning {
		t.Errorf(
			"expected DiagnosticSeverityWarning, got %v",
			diags[0].Severity,
		)
	}

	if diags[0].Code != protocol.String("EUNIMPL") {
		t.Errorf(
			"expected diagnostic code 'EUNIMPL', got %v",
			diags[0].Code,
		)
	}
}

func TestDiagnose_UTF16Columns(t *testing.T) {
	// Line 1: `/* 🔥🔥 */ "😀";`
	// `/* ` (3) + `🔥🔥` (4 UTF-16) + ` */ ` (4) = 11 UTF-16 code units.
	// `"😀"` = 4 UTF-16 code units (`"` + surrogate pair + `"`).
	code := "dml 1.4;\n/* 🔥🔥 */ \"😀\";\n"
	diags, _ := lsp.Diagnose(code)

	if len(diags) == 0 {
		t.Fatal("expected syntax error diagnostic, got 0")
	}

	d := diags[0]
	if d.Range.Start.Line != 1 {
		t.Fatalf("expected error on line 1, got %d", d.Range.Start.Line)
	}
	if d.Range.Start.Character != 11 || d.Range.End.Character != 15 {
		t.Fatalf(
			"expected UTF-16 range [11, 15), got [%d, %d)",
			d.Range.Start.Character,
			d.Range.End.Character,
		)
	}
}
