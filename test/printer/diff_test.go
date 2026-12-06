// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package printer_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/printer"
)

func splitLinesForTest(s string) []string {
	if s == "" {
		return nil
	}
	lines := make([]string, 0, strings.Count(s, "\n")+1)
	start := 0
	for i := range len(s) {
		if s[i] == '\n' {
			lines = append(lines, s[start:i+1])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func applyLineEdits(orig string, edits []printer.LineEdit) string {
	if len(edits) == 0 {
		return orig
	}
	oldLines := splitLinesForTest(orig)
	var b strings.Builder
	b.Grow(len(orig))

	pos := 0
	for _, e := range edits {
		for pos < e.OldStart && pos < len(oldLines) {
			b.WriteString(oldLines[pos])
			pos++
		}
		for _, line := range e.NewLines {
			b.WriteString(line)
		}
		pos = e.OldEnd
	}
	for pos < len(oldLines) {
		b.WriteString(oldLines[pos])
		pos++
	}
	return b.String()
}

func assertValidLineEdits(
	t *testing.T,
	orig, formatted string,
	edits []printer.LineEdit,
) {
	t.Helper()
	for i, e := range edits {
		if e.OldStart < 0 || e.OldEnd < e.OldStart ||
			e.NewStart < 0 || e.NewEnd < e.NewStart {
			t.Fatalf("invalid bounds on edit[%d]: %+v", i, e)
		}
		if e.OldStart == e.OldEnd && e.NewStart == e.NewEnd {
			t.Fatalf("empty edit[%d]: %+v", i, e)
		}
		if i > 0 && edits[i-1].OldEnd >= e.OldStart {
			t.Fatalf(
				"edits must be strictly separated: edit[%d]=%+v edit[%d]=%+v",
				i-1,
				edits[i-1],
				i,
				e,
			)
		}
	}
	reconstructed := applyLineEdits(orig, edits)
	if reconstructed != formatted {
		t.Fatalf(
			"applyLineEdits mismatch:\ngot:\n%q\nwant:\n%q",
			reconstructed,
			formatted,
		)
	}
}

func TestComputeLineEditsRoundTrip(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		orig      string
		formatted string
		wantEdits int
	}{
		{"identical", "a\nb\n", "a\nb\n", 0},
		{"empty_to_text", "", "a\nb\n", 1},
		{"text_to_empty", "a\nb\n", "", 1},
		{"single_line_replace", "a\nb\nc\n", "a\nB\nc\n", 1},
		{"bof_insert", "a\nb\n", "0\na\nb\n", 1},
		{"eof_insert", "a\nb\n", "a\nb\nc\n", 1},
		{"bof_delete", "0\na\nb\n", "a\nb\n", 1},
		{"eof_delete", "a\nb\nc\n", "a\nb\n", 1},
		{"disjoint_hunks", "x\na\nb\nc\nd\ny\n", "X\na\nb\nc\nd\nY\n", 2},
		{"add_trailing_newline", "a\nb", "a\nb\n", 1},
		{"remove_trailing_newline", "a\nb\n", "a\nb", 1},
		{"crlf_partial", "a\r\nb\nc\r\n", "a\nb\nc\n", 2},
		{"crlf_full", "a\r\nb\r\n", "a\nb\n", 1},
		{
			"reorder_adjacent_blocks",
			"1\n2\n3\n4\n5\n",
			"3\n4\n1\n2\n5\n",
			-1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			edits := printer.ComputeLineEdits(tc.orig, tc.formatted)
			if printer.DiffEnabled {
				if tc.wantEdits >= 0 && len(edits) != tc.wantEdits {
					t.Fatalf(
						"got %d edits (%+v), want %d",
						len(edits),
						edits,
						tc.wantEdits,
					)
				}
			} else {
				want := 1
				if tc.orig == tc.formatted {
					want = 0
				}
				if len(edits) != want {
					t.Fatalf(
						"nodiff: got %d edits (%+v), want %d",
						len(edits),
						edits,
						want,
					)
				}
			}
			assertValidLineEdits(t, tc.orig, tc.formatted, edits)
		})
	}
}

func TestComputeLineEditsLargeInputs(t *testing.T) {
	t.Parallel()

	t.Run("SparseEditsInLargeFile", func(t *testing.T) {
		t.Parallel()
		const n = 6000
		var origB, fmtB strings.Builder
		for i := range n {
			line := fmt.Sprintf("    param p_%04d = %d;\n", i, i)
			origB.WriteString(line)
			if i == 100 || i == 3000 || i == 5900 {
				fmtB.WriteString(
					fmt.Sprintf("    param p_%04d = %d;\n", i, i+1),
				)
			} else {
				fmtB.WriteString(line)
			}
		}
		orig := origB.String()
		formatted := fmtB.String()
		edits := printer.ComputeLineEdits(orig, formatted)
		want := 3
		if !printer.DiffEnabled {
			want = 1
		}
		if len(edits) != want {
			t.Fatalf("expected %d edits, got %d", want, len(edits))
		}
		assertValidLineEdits(t, orig, formatted, edits)
	})

	t.Run("AutoJunkDisabledForRepeatedLines", func(t *testing.T) {
		t.Parallel()
		var origB, fmtB strings.Builder
		for i := range 250 {
			origB.WriteString("method m() {\n")
			fmtB.WriteString("method m() {\n")
			if i == 125 {
				origB.WriteString("    x   =   1;\n")
				fmtB.WriteString("    x = 1;\n")
			} else {
				origB.WriteString("    return;\n")
				fmtB.WriteString("    return;\n")
			}
			origB.WriteString("}\n")
			fmtB.WriteString("}\n")
			origB.WriteString("\n")
			fmtB.WriteString("\n")
		}
		orig := origB.String()
		formatted := fmtB.String()
		edits := printer.ComputeLineEdits(orig, formatted)
		if len(edits) != 1 {
			t.Fatalf("expected 1 minimal edit, got %d (%+v)", len(edits), edits)
		}
		assertValidLineEdits(t, orig, formatted, edits)

		udiff := printer.UnifiedDiff(
			orig,
			formatted,
			printer.UnifiedDiffOptions{
				FromFile: "rep.dml",
				ToFile:   "rep.dml",
			},
		)
		if !printer.DiffEnabled {
			if udiff != "" {
				t.Fatalf("nodiff: expected empty diff, got %q", udiff)
			}
			return
		}
		if count := strings.Count(udiff, "@@ "); count != 1 {
			t.Fatalf("expected 1 hunk, got %d:\n%s", count, udiff)
		}
		if !strings.Contains(udiff, "-    x   =   1;\n+    x = 1;\n") {
			t.Fatalf("expected single changed line hunk, got:\n%s", udiff)
		}
		if delCount := strings.Count(udiff, "\n-    "); delCount != 1 {
			t.Fatalf("expected 1 deleted line, got %d:\n%s", delCount, udiff)
		}
		if addCount := strings.Count(udiff, "\n+    "); addCount != 1 {
			t.Fatalf("expected 1 added line, got %d:\n%s", addCount, udiff)
		}
	})

	t.Run("MassiveAllChangedFallback", func(t *testing.T) {
		t.Parallel()
		const n = 5000
		var origB, fmtB strings.Builder
		for i := range n {
			origB.WriteString(fmt.Sprintf("old_%04d\n", i))
			fmtB.WriteString(fmt.Sprintf("new_%04d\n", i))
		}
		orig := origB.String()
		formatted := fmtB.String()
		edits := printer.ComputeLineEdits(orig, formatted)
		if !printer.DiffEnabled && len(edits) != 1 {
			t.Fatalf("nodiff: expected 1 edit, got %d", len(edits))
		}
		if len(edits) == 0 {
			t.Fatalf("expected non-empty edits")
		}
		assertValidLineEdits(t, orig, formatted, edits)
	})
}

func TestUnifiedDiff(t *testing.T) {
	t.Parallel()

	t.Run("IdenticalReturnsEmpty", func(t *testing.T) {
		t.Parallel()
		got := printer.UnifiedDiff("a\n", "a\n", printer.UnifiedDiffOptions{
			FromFile: "a.dml",
			ToFile:   "a.dml",
		})
		if got != "" {
			t.Fatalf("expected empty unified diff, got %q", got)
		}
	})

	t.Run("SingleLineRangeFormat", func(t *testing.T) {
		t.Parallel()
		got := printer.UnifiedDiff("a\n", "b\n", printer.UnifiedDiffOptions{
			FromFile: "a.dml",
			ToFile:   "a.dml",
		})
		want := "--- a.dml\n+++ a.dml\n@@ -1 +1 @@\n-a\n+b\n"
		if !printer.DiffEnabled {
			want = ""
		}
		if got != want {
			t.Fatalf("got:\n%q\nwant:\n%q", got, want)
		}
	})

	t.Run("EmptyToNonEmptyAndNonEmptyToEmpty", func(t *testing.T) {
		t.Parallel()
		ins := printer.UnifiedDiff("", "a\nb\n", printer.UnifiedDiffOptions{
			FromFile: "a.dml",
			ToFile:   "a.dml",
		})
		del := printer.UnifiedDiff("a\nb\n", "", printer.UnifiedDiffOptions{
			FromFile: "a.dml",
			ToFile:   "a.dml",
		})
		if !printer.DiffEnabled {
			if ins != "" || del != "" {
				t.Fatalf("nodiff: expected empty diffs, got %q / %q", ins, del)
			}
			return
		}
		if !strings.Contains(ins, "@@ -0,0 +1,2 @@\n+a\n+b\n") {
			t.Fatalf("unexpected insert unified diff:\n%s", ins)
		}
		if !strings.Contains(del, "@@ -1,2 +0,0 @@\n-a\n-b\n") {
			t.Fatalf("unexpected delete unified diff:\n%s", del)
		}
	})

	t.Run("MergeNearbyHunksAndSplitDistantHunks", func(t *testing.T) {
		t.Parallel()
		// 5 unchanged lines between line 0 and line 6 (<= 2*3) -> 1 hunk.
		nearOrig := "x\n1\n2\n3\n4\n5\ny\n"
		nearFmt := "X\n1\n2\n3\n4\n5\nY\n"
		nearDiff := printer.UnifiedDiff(
			nearOrig,
			nearFmt,
			printer.UnifiedDiffOptions{
				FromFile:     "f.dml",
				ToFile:       "f.dml",
				ContextLines: 3,
			},
		)

		// 7 unchanged lines between line 0 and line 8 (> 2*3) -> 2 hunks.
		farOrig := "x\n1\n2\n3\n4\n5\n6\n7\ny\n"
		farFmt := "X\n1\n2\n3\n4\n5\n6\n7\nY\n"
		farDiff := printer.UnifiedDiff(
			farOrig,
			farFmt,
			printer.UnifiedDiffOptions{
				FromFile:     "f.dml",
				ToFile:       "f.dml",
				ContextLines: 3,
			},
		)
		if !printer.DiffEnabled {
			if nearDiff != "" || farDiff != "" {
				t.Fatalf(
					"nodiff: expected empty diffs, got %q / %q",
					nearDiff,
					farDiff,
				)
			}
			return
		}
		if count := strings.Count(nearDiff, "@@ "); count != 1 {
			t.Fatalf("expected 1 merged hunk, got %d:\n%s", count, nearDiff)
		}
		if count := strings.Count(farDiff, "@@ "); count != 2 {
			t.Fatalf("expected 2 split hunks, got %d:\n%s", count, farDiff)
		}
	})

	t.Run("NoNewlineAtEOF", func(t *testing.T) {
		t.Parallel()
		got := printer.UnifiedDiff("a\nb", "a\nb\n", printer.UnifiedDiffOptions{
			FromFile: "f.dml",
			ToFile:   "f.dml",
		})
		bothNoNL := printer.UnifiedDiff(
			"a\nb",
			"a\nc",
			printer.UnifiedDiffOptions{
				FromFile: "f.dml",
				ToFile:   "f.dml",
			},
		)
		if !printer.DiffEnabled {
			if got != "" || bothNoNL != "" {
				t.Fatalf(
					"nodiff: expected empty diffs, got %q / %q",
					got,
					bothNoNL,
				)
			}
			return
		}
		want := "--- f.dml\n+++ f.dml\n@@ -1,2 +1,2 @@\n a\n-b\n\\ No newline at end of file\n+b\n"
		if got != want {
			t.Fatalf("got:\n%q\nwant:\n%q", got, want)
		}
		if count := strings.Count(
			bothNoNL,
			"\\ No newline at end of file\n",
		); count != 2 {
			t.Fatalf("expected 2 no-newline markers, got:\n%q", bothNoNL)
		}
	})

	t.Run("TimestampFormatting", func(t *testing.T) {
		t.Parallel()
		loc := time.FixedZone("CET", 3600)
		ts := time.Date(2026, 5, 1, 12, 30, 45, 123456000, loc)
		tsStr := printer.FormatDiffTimestamp(ts)
		wantTS := "2026-05-01 11:30:45.123456+00:00"
		if tsStr != wantTS {
			t.Fatalf("FormatDiffTimestamp = %q, want %q", tsStr, wantTS)
		}
		got := printer.UnifiedDiff(
			"a\n",
			"b\n",
			printer.UnifiedDiffOptions{
				FromFile: "dev.dml",
				FromDate: tsStr,
				ToFile:   "dev.dml",
				ToDate:   tsStr,
			},
		)
		if !printer.DiffEnabled {
			if got != "" {
				t.Fatalf("nodiff: expected empty diff, got %q", got)
			}
			return
		}
		wantHeader := "--- dev.dml\t" + wantTS + "\n+++ dev.dml\t" + wantTS + "\n"
		if !strings.HasPrefix(got, wantHeader) {
			t.Fatalf("got:\n%q\nwant prefix:\n%q", got, wantHeader)
		}
	})

	t.Run("PrefixSuffixAndPureInsertDelete", func(t *testing.T) {
		t.Parallel()
		cases := []struct {
			name      string
			orig      string
			formatted string
			wantSub   string
		}{
			{
				name:      "BOFChangeOnly",
				orig:      "old\n1\n2\n3\n4\n5\n",
				formatted: "new\n1\n2\n3\n4\n5\n",
				wantSub:   "@@ -1,4 +1,4 @@\n-old\n+new\n 1\n 2\n 3\n",
			},
			{
				name:      "EOFChangeOnly",
				orig:      "1\n2\n3\n4\n5\nold\n",
				formatted: "1\n2\n3\n4\n5\nnew\n",
				wantSub:   "@@ -3,4 +3,4 @@\n 3\n 4\n 5\n-old\n+new\n",
			},
			{
				name:      "PureMiddleInsert",
				orig:      "1\n2\n3\n4\n5\n6\n",
				formatted: "1\n2\n3\nins\n4\n5\n6\n",
				wantSub:   "@@ -1,6 +1,7 @@\n 1\n 2\n 3\n+ins\n 4\n 5\n 6\n",
			},
			{
				name:      "PureMiddleDelete",
				orig:      "1\n2\n3\ndel\n4\n5\n6\n",
				formatted: "1\n2\n3\n4\n5\n6\n",
				wantSub:   "@@ -1,7 +1,6 @@\n 1\n 2\n 3\n-del\n 4\n 5\n 6\n",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				got := printer.UnifiedDiff(
					tc.orig,
					tc.formatted,
					printer.UnifiedDiffOptions{
						FromFile: "f.dml",
						ToFile:   "f.dml",
					},
				)
				if !printer.DiffEnabled {
					if got != "" {
						t.Fatalf("nodiff: expected empty diff, got %q", got)
					}
					return
				}
				if !strings.Contains(got, tc.wantSub) {
					t.Fatalf("got:\n%s\nwant substring:\n%s", got, tc.wantSub)
				}
			})
		}
	})
}

func TestFormatResultDiffIntegration(t *testing.T) {
	t.Parallel()

	src := "dml   1.4;\ndevice   dev;\n\n\nparam   x = 1;\n"
	res, err := printer.FormatString("dev.dml", src, printer.FormatOptions{
		LineCap: 99,
	})
	if err != nil {
		t.Fatalf("FormatString failed: %v", err)
	}
	if !res.Changed {
		t.Fatalf("expected Changed=true")
	}

	edits := res.LineEdits()
	wantEdits := 2
	if !printer.DiffEnabled {
		wantEdits = 1
	}
	if len(edits) != wantEdits {
		t.Fatalf(
			"expected %d edits, got %d (%+v)",
			wantEdits,
			len(edits),
			edits,
		)
	}
	assertValidLineEdits(t, src, string(res.Formatted), edits)

	udiff := res.UnifiedDiff(printer.UnifiedDiffOptions{
		FromFile: "dev.dml",
		ToFile:   "dev.dml",
	})
	if !printer.DiffEnabled {
		if udiff != "" {
			t.Fatalf("nodiff: expected empty UnifiedDiff, got %q", udiff)
		}
		return
	}
	wantSubstr := "-dml   1.4;\n-device   dev;\n+dml 1.4;\n+device dev;\n"
	if !strings.Contains(udiff, wantSubstr) ||
		!strings.Contains(udiff, "-param   x = 1;\n+param x = 1;\n") {
		t.Fatalf("unexpected UnifiedDiff:\n%s", udiff)
	}
}
