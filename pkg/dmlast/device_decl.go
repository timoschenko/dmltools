// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// DeviceDecl represents a `device <name>;` header directive.
type DeviceDecl interface {
	Decl
	Documented
	Named
	KeywordSpan() Span
	KeywordTokIdx() int
	deviceDeclNode()
}

type deviceDecl struct {
	doc           CommentGroup
	name          Ident
	keywordSpan   Span
	keywordTokIdx int
	nodeSpan      Span
}

func (*deviceDecl) node()           {}
func (*deviceDecl) declNode()       {}
func (*deviceDecl) deviceDeclNode() {}

// Kind returns KindDeviceDecl.
func (*deviceDecl) Kind() NodeKind { return KindDeviceDecl }

// Span returns the source span of the device directive.
func (d *deviceDecl) Span() Span { return d.nodeSpan }

func (d *deviceDecl) Doc() CommentGroup { return d.doc }
func (d *deviceDecl) Name() Ident       { return d.name }
func (d *deviceDecl) KeywordSpan() Span { return d.keywordSpan }
func (d *deviceDecl) KeywordTokIdx() int {
	return d.keywordTokIdx
}
