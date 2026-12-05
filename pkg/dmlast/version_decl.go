// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// VersionDecl represents a `dml <version>;` header directive.
type VersionDecl struct {
	Version       string
	VersionSpan   Span
	VersionTokIdx int
	NodeSpan      Span
}

// Span returns the source span of the version directive.
func (v *VersionDecl) Span() Span { return v.NodeSpan }
func (*VersionDecl) declNode()    {}
