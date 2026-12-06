// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"errors"
	"fmt"

	"github.com/timoschenko/dmltools/pkg/dmlex"
)

// Diagnostic sentinel errors matching DML error codes.
var (
	ErrSyntax        = dmlex.ErrSyntax
	ErrUnimplemented = dmlex.ErrUnimplemented
	ErrDevice        = dmlex.ErrDevice
	ErrDeviceImport  = dmlex.ErrDeviceImport
	ErrImport        = dmlex.ErrImport
	ErrFormat        = dmlex.ErrFormat

	ESYNTAX = dmlex.ESYNTAX
	EUNIMPL = dmlex.EUNIMPL
	EDEVICE = dmlex.EDEVICE
	EDEVIMP = dmlex.EDEVIMP
	EIMPORT = dmlex.EIMPORT
	FFORMAT = dmlex.FFORMAT
)

// Diagnostic represents a syntax or semantic diagnostic attached to a DML
// source location.
type Diagnostic struct {
	info    dmlex.SyntaxErrorInfo
	span    Span
	version string
}

// NewDiagnostic constructs a Diagnostic at 1-based line and column coordinates.
func NewDiagnostic(
	filename string,
	line, column, length int,
	symbol, msg string,
	err error,
) *Diagnostic {
	return &Diagnostic{
		info: dmlex.NewSyntaxErrorInfo(
			filename,
			line,
			column,
			length,
			symbol,
			msg,
			err,
		),
		span: InvalidSpan,
	}
}

func wrapDiagnostic(
	info dmlex.SyntaxErrorInfo,
	src *Source,
) *Diagnostic {
	d := &Diagnostic{
		info: info,
		span: InvalidSpan,
	}
	if verErr, ok := errors.AsType[*dmlex.UnimplementedVersionError](info); ok {
		d.version = verErr.Version
	}
	if src != nil && info.Line() >= 1 {
		lineText := src.LineText(info.Line())
		byteOffset := lineStartByteOffset(src, info.Line())
		colRunes := max(0, info.Column()-1)
		startOffset := byteOffset + runeColToByteOffset(lineText, colRunes)
		symLen := max(1, info.Length())
		if info.Symbol() != "" && info.Symbol() != "<EOF>" {
			symLen = len(info.Symbol())
		}
		d.span = Span{
			start: startOffset,
			end:   min(len(src.Content()), startOffset+symLen),
		}
	}
	return d
}

func lineStartByteOffset(src *Source, line1 int) int {
	if src == nil || line1 <= 1 || line1 > len(src.lineOffsets) {
		return 0
	}
	return src.lineOffsets[line1-1]
}

func runeColToByteOffset(lineText string, runeCol int) int {
	if runeCol <= 0 {
		return 0
	}
	seen := 0
	for i := range lineText {
		if seen >= runeCol {
			return i
		}
		seen++
	}
	return len(lineText)
}

// Error implements the error interface.
func (d *Diagnostic) Error() string {
	if d == nil {
		return ""
	}
	return d.info.Error()
}

// String implements fmt.Stringer.
func (d *Diagnostic) String() string {
	if d == nil {
		return ""
	}
	return d.info.String()
}

// Unwrap returns the underlying sentinel or recognition error.
func (d *Diagnostic) Unwrap() error {
	if d == nil {
		return nil
	}
	return d.info.Unwrap()
}

// Code returns the diagnostic code string (e.g. "ESYNTAX", "EUNIMPL").
func (d *Diagnostic) Code() string {
	if d == nil {
		return ""
	}
	return d.info.Code()
}

// Filename returns the diagnostic file path.
func (d *Diagnostic) Filename() string {
	if d == nil {
		return ""
	}
	return d.info.Filename()
}

// Line returns the 1-based source line number.
func (d *Diagnostic) Line() int {
	if d == nil {
		return 0
	}
	return d.info.Line()
}

// Column returns the 1-based rune column number.
func (d *Diagnostic) Column() int {
	if d == nil {
		return 0
	}
	return d.info.Column()
}

// Length returns the token or diagnostic length in bytes/characters.
func (d *Diagnostic) Length() int {
	if d == nil {
		return 0
	}
	return d.info.Length()
}

// Symbol returns the offending token text if available.
func (d *Diagnostic) Symbol() string {
	if d == nil {
		return ""
	}
	return d.info.Symbol()
}

// Message returns the human-readable diagnostic message.
func (d *Diagnostic) Message() string {
	if d == nil {
		return ""
	}
	return d.info.Message()
}

// Span returns the best-effort UTF-8 byte span of the diagnostic.
func (d *Diagnostic) Span() Span {
	if d == nil {
		return InvalidSpan
	}
	return d.span
}

// IsWarning reports whether this diagnostic represents a non-fatal warning
// (such as EUNIMPL for unsupported DML versions).
func (d *Diagnostic) IsWarning() bool {
	if d == nil {
		return false
	}
	return errors.Is(d, EUNIMPL)
}

// UnsupportedVersion returns the unsupported DML version string if this
// diagnostic is EUNIMPL, or "" otherwise.
func (d *Diagnostic) UnsupportedVersion() string {
	if d == nil {
		return ""
	}
	if d.version != "" {
		return d.version
	}
	if verErr, ok := errors.AsType[*dmlex.UnimplementedVersionError](
		d.info,
	); ok {
		return verErr.Version
	}
	return ""
}

// FormatDiagnostic formats a diagnostic message with location and code.
func FormatDiagnostic(d *Diagnostic) string {
	if d == nil {
		return ""
	}
	return fmt.Sprint(d)
}
