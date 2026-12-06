// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

//go:build !dmltools.nodiff

package printer

import (
	"fmt"
	"strings"

	"github.com/pmezard/go-difflib/difflib"
)

// DiffEnabled reports whether diff support (backed by go-difflib) is compiled
// into this binary.
const DiffEnabled = true

// ComputeLineEdits computes compact, sorted, non-overlapping whole-line edits
// transforming orig into formatted. Returns nil when orig == formatted.
func ComputeLineEdits(orig, formatted string) []LineEdit {
	if orig == formatted {
		return nil
	}
	oldLines := splitLines(orig)
	newLines := splitLines(formatted)
	opcodes := computeOpCodes(oldLines, newLines)

	var edits []LineEdit
	for _, op := range opcodes {
		if op.Tag == 'e' {
			continue
		}
		edits = append(edits, LineEdit{
			OldStart: op.I1,
			OldEnd:   op.I2,
			NewStart: op.J1,
			NewEnd:   op.J2,
			NewLines: newLines[op.J1:op.J2],
		})
	}
	return edits
}

// UnifiedDiff renders a standard unified diff between orig and formatted.
// Returns an empty string when orig == formatted.
func UnifiedDiff(orig, formatted string, opts UnifiedDiffOptions) string {
	if orig == formatted {
		return ""
	}
	ctx := opts.ContextLines
	if ctx <= 0 {
		ctx = DefaultDiffContextLines
	}

	oldLines := splitLinesForUnified(orig)
	newLines := splitLinesForUnified(formatted)
	groups := groupOpCodes(computeOpCodes(oldLines, newLines), ctx)
	if len(groups) == 0 {
		return ""
	}

	var b strings.Builder
	if opts.FromFile != "" || opts.ToFile != "" {
		fromDate := ""
		if opts.FromDate != "" {
			fromDate = "\t" + opts.FromDate
		}
		toDate := ""
		if opts.ToDate != "" {
			toDate = "\t" + opts.ToDate
		}
		fmt.Fprintf(&b, "--- %s%s\n", opts.FromFile, fromDate)
		fmt.Fprintf(&b, "+++ %s%s\n", opts.ToFile, toDate)
	}

	for _, g := range groups {
		first, last := g[0], g[len(g)-1]
		fmt.Fprintf(
			&b,
			"@@ -%s +%s @@\n",
			formatRangeUnified(first.I1, last.I2),
			formatRangeUnified(first.J1, last.J2),
		)
		for _, c := range g {
			switch c.Tag {
			case 'e':
				for _, line := range oldLines[c.I1:c.I2] {
					b.WriteByte(' ')
					b.WriteString(line)
				}
			case 'r', 'd', 'i':
				if c.Tag == 'r' || c.Tag == 'd' {
					for _, line := range oldLines[c.I1:c.I2] {
						b.WriteByte('-')
						b.WriteString(line)
					}
				}
				if c.Tag == 'r' || c.Tag == 'i' {
					for _, line := range newLines[c.J1:c.J2] {
						b.WriteByte('+')
						b.WriteString(line)
					}
				}
			}
		}
	}

	return b.String()
}

func trimCommonLines(oldLines, newLines []string) (prefix, suffix int) {
	limit := min(len(oldLines), len(newLines))
	for prefix < limit && oldLines[prefix] == newLines[prefix] {
		prefix++
	}

	remLimit := min(len(oldLines)-prefix, len(newLines)-prefix)
	for suffix < remLimit &&
		oldLines[len(oldLines)-1-suffix] == newLines[len(newLines)-1-suffix] {
		suffix++
	}
	return prefix, suffix
}

func computeOpCodes(oldLines, newLines []string) []difflib.OpCode {
	prefix, suffix := trimCommonLines(oldLines, newLines)
	oldMidEnd := len(oldLines) - suffix
	newMidEnd := len(newLines) - suffix

	var midOps []difflib.OpCode
	if prefix < oldMidEnd || prefix < newMidEnd {
		switch {
		case prefix == oldMidEnd:
			midOps = []difflib.OpCode{{
				Tag: 'i',
				I1:  prefix,
				I2:  prefix,
				J1:  prefix,
				J2:  newMidEnd,
			}}
		case prefix == newMidEnd:
			midOps = []difflib.OpCode{{
				Tag: 'd',
				I1:  prefix,
				I2:  oldMidEnd,
				J1:  prefix,
				J2:  prefix,
			}}
		default:
			// Disable autoJunk so repeated DML boilerplate lines ("\n", "}\n",
			// "return;\n") still anchor matches in files >= 200 lines.
			midOps = difflib.NewMatcherWithJunk(
				oldLines[prefix:oldMidEnd],
				newLines[prefix:newMidEnd],
				false,
				nil,
			).GetOpCodes()
			for i := range midOps {
				midOps[i].I1 += prefix
				midOps[i].I2 += prefix
				midOps[i].J1 += prefix
				midOps[i].J2 += prefix
			}
		}
	}

	ops := make([]difflib.OpCode, 0, len(midOps)+2)
	if prefix > 0 {
		ops = append(ops, difflib.OpCode{
			Tag: 'e',
			I1:  0,
			I2:  prefix,
			J1:  0,
			J2:  prefix,
		})
	}
	ops = append(ops, midOps...)
	if suffix > 0 {
		ops = append(ops, difflib.OpCode{
			Tag: 'e',
			I1:  oldMidEnd,
			I2:  len(oldLines),
			J1:  newMidEnd,
			J2:  len(newLines),
		})
	}
	return ops
}

func groupOpCodes(codes []difflib.OpCode, n int) [][]difflib.OpCode {
	if len(codes) == 0 {
		return nil
	}
	if n < 0 {
		n = DefaultDiffContextLines
	}

	work := make([]difflib.OpCode, len(codes))
	copy(work, codes)

	if work[0].Tag == 'e' {
		c := work[0]
		work[0] = difflib.OpCode{
			Tag: c.Tag,
			I1:  max(c.I1, c.I2-n),
			I2:  c.I2,
			J1:  max(c.J1, c.J2-n),
			J2:  c.J2,
		}
	}
	if work[len(work)-1].Tag == 'e' {
		c := work[len(work)-1]
		work[len(work)-1] = difflib.OpCode{
			Tag: c.Tag,
			I1:  c.I1,
			I2:  min(c.I2, c.I1+n),
			J1:  c.J1,
			J2:  min(c.J2, c.J1+n),
		}
	}

	nn := n + n
	var groups [][]difflib.OpCode
	var group []difflib.OpCode
	for _, c := range work {
		i1, i2, j1, j2 := c.I1, c.I2, c.J1, c.J2
		if c.Tag == 'e' && i2-i1 > nn {
			group = append(group, difflib.OpCode{
				Tag: c.Tag,
				I1:  i1,
				I2:  min(i2, i1+n),
				J1:  j1,
				J2:  min(j2, j1+n),
			})
			groups = append(groups, group)
			group = nil
			i1 = max(i1, i2-n)
			j1 = max(j1, j2-n)
		}
		group = append(group, difflib.OpCode{
			Tag: c.Tag,
			I1:  i1,
			I2:  i2,
			J1:  j1,
			J2:  j2,
		})
	}
	if len(group) > 0 && !(len(group) == 1 && group[0].Tag == 'e') {
		groups = append(groups, group)
	}
	return groups
}

func formatRangeUnified(start, stop int) string {
	beginning := start + 1
	length := stop - start
	if length == 1 {
		return fmt.Sprintf("%d", beginning)
	}
	if length == 0 {
		beginning--
	}
	return fmt.Sprintf("%d,%d", beginning, length)
}

func splitLinesForUnified(s string) []string {
	lines := splitLines(s)
	if len(lines) > 0 && !strings.HasSuffix(lines[len(lines)-1], "\n") {
		lines[len(lines)-1] += "\n\\ No newline at end of file\n"
	}
	return lines
}
