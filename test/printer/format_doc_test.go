// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package printer_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlex"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
	"github.com/timoschenko/dmltools/pkg/printer"
)

func TestNewSettings_DefaultsAndCustom(t *testing.T) {
	t.Parallel()

	def := printer.NewSettings(0, 0)
	if def.LineCap() != printer.DefaultLineCap {
		t.Errorf("LineCap = %d, want %d", def.LineCap(), printer.DefaultLineCap)
	}
	if def.TabWidth() != printer.TabSize {
		t.Errorf("TabWidth = %d, want %d", def.TabWidth(), printer.TabSize)
	}

	custom := printer.NewSettings(80, 2)
	if custom.LineCap() != 80 {
		t.Errorf("LineCap = %d, want 80", custom.LineCap())
	}
	if custom.TabWidth() != 2 {
		t.Errorf("TabWidth = %d, want 2", custom.TabWidth())
	}
}

func TestFormatString_BasicAndOptions(t *testing.T) {
	t.Parallel()

	t.Run("DefaultSettings_Reformat", func(t *testing.T) {
		t.Parallel()
		src := "dml   1.4;\ndevice   test_dev;\nbank b {\nmethod m() { return; }\n}\n"
		res, err := printer.FormatString(
			"test.dml",
			src,
			printer.FormatOptions{},
		)
		if err != nil {
			t.Fatalf("FormatString failed: %v", err)
		}
		if !res.Changed {
			t.Fatalf("expected Changed=true")
		}
		want := "dml 1.4;\ndevice test_dev;\n\n\nbank b {\n    method m() {\n        return;\n    }\n}\n"
		if string(res.Formatted) != want {
			t.Errorf("got:\n%s\nwant:\n%s", string(res.Formatted), want)
		}
	})

	t.Run("CustomTabWidth_WithSafetyCheck", func(t *testing.T) {
		t.Parallel()
		src := "dml 1.4;\ndevice dev;\nbank b {\nmethod m() {\nreturn;\n}\n}\n"
		for _, tabWidth := range []int{2, 8} {
			res, err := printer.FormatString(
				"tab.dml",
				src,
				printer.FormatOptions{TabWidth: tabWidth, Fast: false},
			)
			if err != nil {
				t.Fatalf("FormatString(tabWidth=%d) failed: %v", tabWidth, err)
			}
			if !res.Changed {
				t.Fatalf("tabWidth=%d: expected Changed=true", tabWidth)
			}
			indent := strings.Repeat(" ", tabWidth)
			want := "dml 1.4;\ndevice dev;\n\n\nbank b {\n" +
				indent + "method m() {\n" +
				indent + indent + "return;\n" +
				indent + "}\n}\n"
			if string(res.Formatted) != want {
				t.Errorf(
					"tabWidth=%d: got:\n%s\nwant:\n%s",
					tabWidth,
					string(res.Formatted),
					want,
				)
			}
		}
	})

	t.Run("CustomLineCap", func(t *testing.T) {
		t.Parallel()
		src := "dml 1.4;\n\ndevice dev;\n\nmethod foo(int alpha, int beta, int gamma) {\n}\n"
		resNarrow, err := printer.FormatString(
			"cap.dml",
			src,
			printer.FormatOptions{LineCap: 25},
		)
		if err != nil {
			t.Fatalf("narrow FormatString failed: %v", err)
		}
		if !resNarrow.Changed {
			t.Fatalf("expected narrow lineCap to wrap")
		}
		if !strings.Contains(string(resNarrow.Formatted), "\n    int alpha,") {
			t.Errorf(
				"expected wrapped parameter list, got:\n%s",
				string(resNarrow.Formatted),
			)
		}
	})

	t.Run("Unchanged", func(t *testing.T) {
		t.Parallel()
		src := "dml 1.4;\n\ndevice dev;\n"
		res, err := printer.FormatString("ok.dml", src, printer.FormatOptions{})
		if err != nil {
			t.Fatalf("FormatString failed: %v", err)
		}
		if res.Changed {
			t.Errorf("expected Changed=false, got formatted=%q", res.Formatted)
		}
	})

	t.Run("Empty", func(t *testing.T) {
		t.Parallel()
		res, err := printer.FormatString(
			"empty.dml",
			"",
			printer.FormatOptions{},
		)
		if err != nil {
			t.Fatalf("FormatString failed: %v", err)
		}
		if res.Changed || len(res.Formatted) != 0 {
			t.Errorf("expected empty unchanged result, got %+v", res)
		}
	})

	t.Run("SyntaxError", func(t *testing.T) {
		t.Parallel()
		res, err := printer.FormatString(
			"bad.dml",
			"dml 1.4;\ninvalid !!! ;\n",
			printer.FormatOptions{},
		)
		if err != nil {
			t.Fatalf("expected nil error for syntax error, got %v", err)
		}
		if !res.HasParserError || len(res.SyntaxErrors) == 0 {
			t.Errorf("expected syntax error flags set, got %+v", res)
		}
		if res.Changed {
			t.Errorf("expected Changed=false on syntax error")
		}
	})

	t.Run("DML12_Unimplemented", func(t *testing.T) {
		t.Parallel()
		res, err := printer.FormatString(
			"legacy.dml",
			"dml 1.2;\ndevice legacy;\n",
			printer.FormatOptions{},
		)
		if err != nil {
			t.Fatalf("expected nil error for dml 1.2, got %v", err)
		}
		if res.UnimplementedVersion != "1.2" {
			t.Errorf(
				"UnimplementedVersion = %q, want %q",
				res.UnimplementedVersion,
				"1.2",
			)
		}
		if res.Changed {
			t.Errorf("expected Changed=false on dml 1.2")
		}
	})
}

func TestValidateFormatting(t *testing.T) {
	t.Parallel()

	t.Run("SyntaxError", func(t *testing.T) {
		t.Parallel()
		bad := []byte("dml 1.4;\nbad syntax !!!")
		err := printer.ValidateFormatting(
			"bad.dml",
			bad,
			stream.Hash{},
			printer.DefaultSettings(printer.DefaultLineCap),
		)
		if !errors.Is(err, dmlex.FFORMAT) {
			t.Fatalf("expected errors.Is(err, dmlex.FFORMAT), got %v", err)
		}
	})

	t.Run("NonIdempotent", func(t *testing.T) {
		t.Parallel()
		unformatted := []byte("dml   1.4;\ndevice   dev;\n")
		hb := stream.NewHashedBufferFromString(
			"unformatted.dml",
			string(unformatted),
		)
		err := printer.ValidateFormatting(
			"unformatted.dml",
			unformatted,
			hb.Hash(),
			printer.DefaultSettings(printer.DefaultLineCap),
		)
		if !errors.Is(err, dmlex.FFORMAT) {
			t.Fatalf("expected errors.Is(err, dmlex.FFORMAT), got %v", err)
		}
	})
}
