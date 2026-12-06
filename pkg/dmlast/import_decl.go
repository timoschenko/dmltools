// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ImportDecl represents an `import "<path>";` declaration.
type ImportDecl interface {
	Decl
	Documented
	Path() string
	RawPath() string
	PathSpan() Span
	importDeclNode()
}

type importDecl struct {
	doc      CommentGroup
	path     string
	rawPath  string
	pathSpan Span
	nodeSpan Span
}

func (*importDecl) node()           {}
func (*importDecl) declNode()       {}
func (*importDecl) importDeclNode() {}

// Kind returns KindImportDecl.
func (*importDecl) Kind() NodeKind { return KindImportDecl }

// Span returns the source span of the import declaration.
func (i *importDecl) Span() Span { return i.nodeSpan }

func (i *importDecl) Doc() CommentGroup { return i.doc }
func (i *importDecl) Path() string      { return i.path }
func (i *importDecl) RawPath() string   { return i.rawPath }
func (i *importDecl) PathSpan() Span    { return i.pathSpan }
