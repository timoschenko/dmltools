// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import "strings"

// File represents a parsed DML source file.
type File struct {
	Source          *Source
	Version         *VersionDecl
	Provisionals    []*ProvisionalDecl
	Device          *DeviceDecl
	Bitorder        *BitorderDecl
	Decls           []Decl
	Tokens          []Token
	Diagnostics     []*Diagnostic
	HasSyntaxErrors bool
}

// Span returns the full source span of the file.
func (f *File) Span() Span {
	if f == nil || f.Source == nil {
		return InvalidSpan
	}
	return Span{Start: 0, End: len(f.Source.Content())}
}

// IsDML12 reports whether the file declares `dml 1.2;`.
func (f *File) IsDML12() bool {
	return f != nil && f.Version != nil &&
		strings.TrimSpace(f.Version.Version) == "1.2"
}

// UnsupportedVersion returns the unsupported DML version string if any
// diagnostic reports EUNIMPL, or "" otherwise.
func (f *File) UnsupportedVersion() string {
	if f == nil {
		return ""
	}
	for _, d := range f.Diagnostics {
		if ver := d.UnsupportedVersion(); ver != "" {
			return ver
		}
	}
	return ""
}
