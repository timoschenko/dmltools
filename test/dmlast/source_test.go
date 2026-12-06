// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
)

func TestSourceCoordinatesAndUTF16(t *testing.T) {
	code := "dml 1.4;\r\n/* 🔥🔥 */ \"😀\";\r\n"
	src := dmlast.NewSource("utf16.dml", code, stream.Hash{})

	if src.Filename() != "utf16.dml" {
		t.Fatalf("unexpected filename %q", src.Filename())
	}
	if src.LineCount() != 3 {
		t.Fatalf("LineCount = %d, want 3", src.LineCount())
	}
	if got := src.LineText(2); got != `/* 🔥🔥 */ "😀";` {
		t.Fatalf("LineText(2) = %q", got)
	}

	emojiIdx := strings.Index(code, `"😀"`)
	sp := dmlast.NewSpan(emojiIdx, emojiIdx+len(`"😀"`))
	if got := src.Text(sp); got != `"😀"` {
		t.Fatalf("Text(sp) = %q", got)
	}

	l1, c1 := src.LineCol(emojiIdx)
	if l1 != 2 || c1 != 10 {
		t.Fatalf("LineCol = (%d, %d), want (2, 10)", l1, c1)
	}

	rng := src.UTF16Range(sp)
	if rng.StartLine() != 1 || rng.StartChar() != 11 ||
		rng.EndLine() != 1 || rng.EndChar() != 15 {
		t.Fatalf("UTF16Range = %+v, want line 1 [11, 15)", rng)
	}

	pos := src.Position(emojiIdx)
	if pos.Line() != 2 || pos.Column() != 10 || pos.UTF16Col() != 11 ||
		pos.Filename() != "utf16.dml" || pos.Offset() != emojiIdx {
		t.Fatalf("Position = %+v", pos)
	}
}

func TestSourceNilSafetyAndRuneColToUTF16(t *testing.T) {
	if got := dmlast.RuneColToUTF16("a😀b", 2); got != 3 {
		t.Fatalf("RuneColToUTF16 = %d, want 3", got)
	}

	sp := dmlast.NewSpan(2, 5)
	var nilSrc *dmlast.Source
	if nilSrc.Filename() != "" || nilSrc.Content() != "" ||
		nilSrc.LineCount() != 0 || nilSrc.LineText(1) != "" ||
		nilSrc.Text(sp) != "" || nilSrc.Hash() != (stream.Hash{}) {
		t.Fatal("expected nil *Source methods to return zero values")
	}
	if l, c := nilSrc.LineCol(0); l != 1 || c != 1 {
		t.Fatalf("nilSrc.LineCol(0) = (%d, %d), want (1, 1)", l, c)
	}
	if rng := nilSrc.UTF16Range(sp); rng != (dmlast.LineColRange{}) {
		t.Fatalf("nilSrc.UTF16Range = %+v, want zero", rng)
	}
}
