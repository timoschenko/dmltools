// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// VarDecl represents a `local`, `static`, `session`, or `saved` variable
// declaration (single or tuple).
type VarDecl interface {
	Decl
	Documented
	Storage() StorageKind
	Vars() []FieldVar
	Init() Expr
	varDeclNode()
}

type varDecl struct {
	doc      CommentGroup
	storage  StorageKind
	vars     []FieldVar
	init     Expr
	nodeSpan Span
}

func (*varDecl) node()        {}
func (*varDecl) declNode()    {}
func (*varDecl) varDeclNode() {}

// Kind returns KindVarDecl.
func (*varDecl) Kind() NodeKind { return KindVarDecl }

// Span returns the source span of the variable declaration.
func (v *varDecl) Span() Span { return v.nodeSpan }

func (v *varDecl) Doc() CommentGroup    { return v.doc }
func (v *varDecl) Storage() StorageKind { return v.storage }
func (v *varDecl) Vars() []FieldVar     { return v.vars }
func (v *varDecl) Init() Expr           { return v.init }
