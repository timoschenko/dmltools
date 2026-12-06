// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ForStmt represents a `for (init; cond; post) body` statement.
type ForStmt interface {
	Stmt
	Init() []Stmt
	Cond() Expr
	Post() []Stmt
	Body() Stmt
	forStmtNode()
}

type forStmt struct {
	init     []Stmt // DeclStmt, AssignStmt, AssignOpStmt, or ExprStmt
	cond     Expr
	post     []Stmt
	body     Stmt
	nodeSpan Span
}

func (*forStmt) node()        {}
func (*forStmt) stmtNode()    {}
func (*forStmt) forStmtNode() {}

// Kind returns KindForStmt.
func (*forStmt) Kind() NodeKind { return KindForStmt }

// Span returns the source span of the for statement.
func (f *forStmt) Span() Span { return f.nodeSpan }

func (f *forStmt) Init() []Stmt { return f.init }
func (f *forStmt) Cond() Expr   { return f.cond }
func (f *forStmt) Post() []Stmt { return f.post }
func (f *forStmt) Body() Stmt   { return f.body }
