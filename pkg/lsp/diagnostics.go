// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

// Diagnose parses DML content and returns syntax errors as LSP diagnostics,
// along with the parsed AST (which is non-nil unless completely unparseable).
func Diagnose(content string) ([]protocol.Diagnostic, *dmlast.File) {
	return diagnoseFile("memory", content)
}

func diagnoseFile(name, content string) ([]protocol.Diagnostic, *dmlast.File) {
	file := dmlast.ParseString(name, content, dmlast.ParseFull)
	if file == nil || len(file.Diagnostics) == 0 {
		return []protocol.Diagnostic{}, file
	}

	diags := make([]protocol.Diagnostic, 0, len(file.Diagnostics))
	for _, d := range file.Diagnostics {
		rng := file.Source.UTF16Range(d.Span())
		if d.Symbol() == "" || d.Symbol() == "<EOF>" {
			length := uint32(1)
			if d.Length() > 0 {
				length = uint32(d.Length()) //nolint:gosec // Length > 0
			}
			rng = fallbackDiagRange(file.Source, d, length)
		} else if !d.Span().IsValid() ||
			(rng.StartLine == rng.EndLine && rng.EndChar <= rng.StartChar) {
			symLen := max(uint32(1), dmlast.UTF16Len(d.Symbol()))
			rng = fallbackDiagRange(file.Source, d, symLen)
		}

		severity := protocol.DiagnosticSeverityError
		var code protocol.ProgressToken
		if d.IsWarning() {
			severity = protocol.DiagnosticSeverityWarning
			code = protocol.String(d.Code())
		}

		diags = append(diags, protocol.Diagnostic{
			Range: protocol.Range{
				Start: protocol.Position{
					Line:      rng.StartLine,
					Character: rng.StartChar,
				},
				End: protocol.Position{
					Line:      rng.EndLine,
					Character: rng.EndChar,
				},
			},
			Severity: severity,
			Code:     code,
			Source:   protocol.NewOptional("dml"),
			Message:  protocol.String(d.Message()),
		})
	}

	return diags, file
}

func fallbackDiagRange(
	src *dmlast.Source,
	d *dmlast.Diagnostic,
	length uint32,
) dmlast.LineColRange {
	line := uint32(max(0, d.Line()-1)) //nolint:gosec // clamped >= 0
	col := dmlast.RuneColToUTF16(
		src.LineText(d.Line()),
		max(0, d.Column()-1),
	)
	return dmlast.LineColRange{
		StartLine: line,
		StartChar: col,
		EndLine:   line,
		EndChar:   col + length,
	}
}
