// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestDiagnosticsAndUnimplementedVersion(t *testing.T) {
	dml12 := dmlast.ParseString(
		"old.dml",
		"dml 1.2;\ndevice d;\n",
		dmlast.ParseFull,
	)
	if !dml12.IsDML12() {
		t.Fatal("expected IsDML12() == true")
	}
	if dml12.HasSyntaxErrors {
		t.Fatal("EUNIMPL warning should not set HasSyntaxErrors")
	}
	if dml12.UnsupportedVersion() != "1.2" {
		t.Fatalf(
			"UnsupportedVersion() = %q, want 1.2",
			dml12.UnsupportedVersion(),
		)
	}
	if len(dml12.Diagnostics) != 1 ||
		!dml12.Diagnostics[0].IsWarning() ||
		!errors.Is(dml12.Diagnostics[0], dmlast.EUNIMPL) ||
		dml12.Diagnostics[0].Code() != "EUNIMPL" {
		t.Fatalf("unexpected DML 1.2 diagnostics: %+v", dml12.Diagnostics)
	}

	bad := dmlast.ParseString(
		"err.dml",
		"dml 1.4;\n/* 🔥🔥 */ \"😀\";\n",
		dmlast.ParseFull,
	)
	if !bad.HasSyntaxErrors || len(bad.Diagnostics) == 0 {
		t.Fatal("expected syntax error diagnostic")
	}
	d := bad.Diagnostics[0]
	if d.IsWarning() || !errors.Is(d, dmlast.ESYNTAX) {
		t.Fatalf("expected ESYNTAX diagnostic, got %+v", d)
	}
	rng := bad.Source.UTF16Range(d.Span())
	if rng.StartLine != 1 || rng.StartChar != 11 || rng.EndChar != 15 {
		t.Fatalf("unexpected diagnostic UTF16Range: %+v", rng)
	}
}

func TestDiagnosticAccessors(t *testing.T) {
	diag := dmlast.NewDiagnostic(
		"file.dml",
		2,
		5,
		3,
		"foo",
		"unexpected foo",
		dmlast.ESYNTAX,
	)
	if diag.Filename() != "file.dml" || diag.Line() != 2 ||
		diag.Column() != 5 || diag.Length() != 3 ||
		diag.Symbol() != "foo" || diag.Message() != "unexpected foo" {
		t.Fatalf("unexpected diagnostic fields: %+v", diag)
	}
	if !errors.Is(diag.Unwrap(), dmlast.ESYNTAX) {
		t.Fatalf("Unwrap() = %v, want ESYNTAX", diag.Unwrap())
	}
	if !strings.Contains(diag.Error(), "unexpected foo") ||
		diag.String() != diag.Error() ||
		dmlast.FormatDiagnostic(diag) != diag.Error() {
		t.Fatalf("unexpected formatted diagnostic: %q", diag.Error())
	}
	if dmlast.FormatDiagnostic(nil) != "" {
		t.Fatal("expected FormatDiagnostic(nil) to return empty string")
	}
}
