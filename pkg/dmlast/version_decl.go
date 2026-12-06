// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// VersionDecl represents a `dml <version>;` header directive.
type VersionDecl interface {
	Decl
	Version() string
	VersionSpan() Span
	VersionTokIdx() int
	versionDeclNode()
}

type versionDecl struct {
	version       string
	versionSpan   Span
	versionTokIdx int
	nodeSpan      Span
}

func (*versionDecl) node()            {}
func (*versionDecl) declNode()        {}
func (*versionDecl) versionDeclNode() {}

// Kind returns KindVersionDecl.
func (*versionDecl) Kind() NodeKind { return KindVersionDecl }

// Span returns the source span of the version directive.
func (v *versionDecl) Span() Span { return v.nodeSpan }

func (v *versionDecl) Version() string   { return v.version }
func (v *versionDecl) VersionSpan() Span { return v.versionSpan }
func (v *versionDecl) VersionTokIdx() int {
	return v.versionTokIdx
}
