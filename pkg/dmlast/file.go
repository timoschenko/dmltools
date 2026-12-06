// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import "strings"

// File represents a parsed DML source file.
type File interface {
	DeclContainer
	Source() *Source
	Version() VersionDecl
	Provisionals() []ProvisionalDecl
	Device() DeviceDecl
	Bitorder() BitorderDecl
	Tokens() []Token
	Diagnostics() []*Diagnostic
	HasSyntaxErrors() bool
	IsDML12() bool
	UnsupportedVersion() string
	CollectImports() []ImportDecl
	fileNode()
}

type fileNode struct {
	source          *Source
	version         VersionDecl
	provisionals    []ProvisionalDecl
	device          DeviceDecl
	bitorder        BitorderDecl
	decls           []Decl
	tokens          []Token
	diagnostics     []*Diagnostic
	hasSyntaxErrors bool
}

func (*fileNode) node()     {}
func (*fileNode) fileNode() {}

// Kind returns KindFile.
func (*fileNode) Kind() NodeKind { return KindFile }

// Span returns the full source span of the file.
func (f *fileNode) Span() Span {
	if f.source == nil {
		return InvalidSpan
	}
	return Span{start: 0, end: len(f.source.Content())}
}

func (f *fileNode) Source() *Source                 { return f.source }
func (f *fileNode) Version() VersionDecl            { return f.version }
func (f *fileNode) Provisionals() []ProvisionalDecl { return f.provisionals }
func (f *fileNode) Device() DeviceDecl              { return f.device }
func (f *fileNode) Bitorder() BitorderDecl          { return f.bitorder }
func (f *fileNode) Decls() []Decl                   { return f.decls }
func (f *fileNode) Tokens() []Token                 { return f.tokens }
func (f *fileNode) Diagnostics() []*Diagnostic      { return f.diagnostics }
func (f *fileNode) HasSyntaxErrors() bool           { return f.hasSyntaxErrors }

// IsDML12 reports whether the file declares `dml 1.2;`.
func (f *fileNode) IsDML12() bool {
	return f.version != nil &&
		strings.TrimSpace(f.version.Version()) == "1.2"
}

// UnsupportedVersion returns the unsupported DML version string if any
// diagnostic reports EUNIMPL, or "" otherwise.
func (f *fileNode) UnsupportedVersion() string {
	for _, d := range f.diagnostics {
		if ver := d.UnsupportedVersion(); ver != "" {
			return ver
		}
	}
	return ""
}

// CollectImports returns all top-level ImportDecl nodes in f in source order,
// including imports nested inside top-level #if / #else directives.
func (f *fileNode) CollectImports() []ImportDecl {
	return CollectImports(f)
}
