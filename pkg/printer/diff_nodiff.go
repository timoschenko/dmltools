// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

//go:build dmltools.nodiff

package printer

// DiffEnabled reports whether diff support (backed by go-difflib) is compiled
// into this binary.
const DiffEnabled = false

// ComputeLineEdits returns a single whole-document edit when orig != formatted
// because fine-grained diffing is disabled in dmltools.nodiff builds.
func ComputeLineEdits(orig, formatted string) []LineEdit {
	if orig == formatted {
		return nil
	}
	oldLines := splitLines(orig)
	newLines := splitLines(formatted)
	return []LineEdit{
		{
			OldStart: 0,
			OldEnd:   len(oldLines),
			NewStart: 0,
			NewEnd:   len(newLines),
			NewLines: newLines,
		},
	}
}

// UnifiedDiff returns an empty string in dmltools.nodiff builds.
func UnifiedDiff(_, _ string, _ UnifiedDiffOptions) string {
	return ""
}
