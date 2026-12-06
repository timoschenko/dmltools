// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// MethodDecl represents a method declaration or definition.
type MethodDecl interface {
	Decl
	Documented
	Named
	Qualifiers() MethodQualifiers
	Params() []ParamVar
	Results() []ParamVar
	Throws() bool
	IsDefault() bool
	Body() BlockStmt
	methodDeclNode()
}

type methodDecl struct {
	doc        CommentGroup
	name       Ident
	qualifiers MethodQualifiers
	params     []ParamVar
	results    []ParamVar
	throws     bool
	isDefault  bool
	body       BlockStmt
	nodeSpan   Span
}

func (*methodDecl) node()           {}
func (*methodDecl) declNode()       {}
func (*methodDecl) methodDeclNode() {}

// Kind returns KindMethodDecl.
func (*methodDecl) Kind() NodeKind { return KindMethodDecl }

// Span returns the source span of the method declaration.
func (m *methodDecl) Span() Span { return m.nodeSpan }

func (m *methodDecl) Doc() CommentGroup            { return m.doc }
func (m *methodDecl) Name() Ident                  { return m.name }
func (m *methodDecl) Qualifiers() MethodQualifiers { return m.qualifiers }
func (m *methodDecl) Params() []ParamVar           { return m.params }
func (m *methodDecl) Results() []ParamVar          { return m.results }
func (m *methodDecl) Throws() bool                 { return m.throws }
func (m *methodDecl) IsDefault() bool              { return m.isDefault }
func (m *methodDecl) Body() BlockStmt              { return m.body }
