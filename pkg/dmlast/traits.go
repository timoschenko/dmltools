// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Documented is implemented by declarations that can carry an attached doc
// comment group.
type Documented interface {
	Node
	Doc() CommentGroup
}

// Named is implemented by AST nodes that have an identifier name.
// Note that NamedType type references also implement Named; for bare
// `signed` or `unsigned` types, Name() may be nil.
type Named interface {
	Node
	Name() Ident
}

// Templated is implemented by declarations that attach template references.
type Templated interface {
	Decl
	Documented
	Templates() []Ident
}

// TemplateRef is implemented by AST nodes that reference a single template by
// identifier.
type TemplateRef interface {
	Node
	Template() Ident
}

// DeclContainer is implemented by AST nodes that contain a slice of child
// declarations.
type DeclContainer interface {
	Node
	Decls() []Decl
}

// StmtContainer is implemented by statement nodes that contain a slice of child
// statements.
type StmtContainer interface {
	Stmt
	Stmts() []Stmt
}

// CompositeType is implemented by C/DML composite types that contain member
// field declarators.
type CompositeType interface {
	TypeExpr
	Fields() []FieldVar
}

// TaggedType is implemented by composite types that can carry an optional tag
// identifier and body (struct, union).
type TaggedType interface {
	CompositeType
	Tag() Ident
	HasBody() bool
}

// WrappedType is implemented by type expressions that wrap an inner element
// type (array, function, pointer, qualified, vect).
type WrappedType interface {
	TypeExpr
	Elem() TypeExpr
}

// FieldParamList is implemented by declarations and types carrying a parameter
// list of FieldVar declarators (hook decl, hook type, function type).
type FieldParamList interface {
	Node
	Params() []FieldVar
}

// Typed is implemented by AST nodes that hold a TypeExpr.
type Typed interface {
	Node
	Type() TypeExpr
}

// TypedBinding is implemented by typed named bindings with constness metadata
// (FieldVar, ParamVar).
type TypedBinding interface {
	Named
	Typed
	IsConst() bool
}

// SingleVarDecl is implemented by declarations wrapping a single FieldVar
// declarator (TypedefDecl, ExternDecl).
type SingleVarDecl interface {
	Decl
	Documented
	Var() FieldVar
}

// Scoped is implemented by statements that introduce a dedicated lexical scope
// span (AfterStmt, ForeachStmt, SelectStmt).
type Scoped interface {
	Stmt
	ScopeSpan() Span
}

// IterStmt is implemented by iteration statements with a loop variable,
// iterable expression, and body (ForeachStmt, SelectStmt).
type IterStmt interface {
	Scoped
	IsPreproc() bool
	Var() Ident
	Iter() Expr
	Body() Stmt
}

// TokenNode is implemented by leaf AST nodes associated with a single source
// token index (Ident, BasicLit, KeywordExpr, Comment).
type TokenNode interface {
	Node
	TokIdx() int
}

// BadNode is implemented by error-recovery fallback nodes (BadDecl, BadStmt,
// BadExpr, BadType).
type BadNode interface {
	Node
	badNode()
}
