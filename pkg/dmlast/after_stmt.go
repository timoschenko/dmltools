// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// AfterStmt represents an `after ...: call;` statement.
type AfterStmt interface {
	Scoped
	Delay() Expr
	Unit() string
	UnitSpan() Span
	UnitTokIdx() int
	HasArrow() bool
	ArrowSpan() Span
	HookArgs() []Ident
	Call() Expr
	afterStmtNode()
}

type afterStmt struct {
	delay      Expr
	unit       string
	unitSpan   Span
	unitTokIdx int
	hasArrow   bool
	arrowSpan  Span
	hookArgs   []Ident
	call       Expr
	scopeSpan  Span
	nodeSpan   Span
}

func (*afterStmt) node()          {}
func (*afterStmt) stmtNode()      {}
func (*afterStmt) afterStmtNode() {}

// Kind returns KindAfterStmt.
func (*afterStmt) Kind() NodeKind { return KindAfterStmt }

// Span returns the source span of the after statement.
func (a *afterStmt) Span() Span { return a.nodeSpan }

func (a *afterStmt) Delay() Expr       { return a.delay }
func (a *afterStmt) Unit() string      { return a.unit }
func (a *afterStmt) UnitSpan() Span    { return a.unitSpan }
func (a *afterStmt) UnitTokIdx() int   { return a.unitTokIdx }
func (a *afterStmt) HasArrow() bool    { return a.hasArrow }
func (a *afterStmt) ArrowSpan() Span   { return a.arrowSpan }
func (a *afterStmt) HookArgs() []Ident { return a.hookArgs }
func (a *afterStmt) Call() Expr        { return a.call }
func (a *afterStmt) ScopeSpan() Span   { return a.scopeSpan }
