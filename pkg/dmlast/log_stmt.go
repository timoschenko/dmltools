// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// LogStmt represents a `log ...: fmt, args...;` statement.
type LogStmt interface {
	Stmt
	KindText() string
	KindSpan() Span
	KindTokIdx() int
	KindIsIdent() bool
	KindIsString() bool
	Level() Expr
	ThenLevel() Expr
	Group() Expr
	Format() Expr
	Args() []Expr
	logStmtNode()
}

type logStmt struct {
	kindText     string
	kindSpan     Span
	kindTokIdx   int
	kindIsIdent  bool
	kindIsString bool
	level        Expr
	thenLevel    Expr
	group        Expr
	format       Expr
	args         []Expr
	nodeSpan     Span
}

func (*logStmt) node()        {}
func (*logStmt) stmtNode()    {}
func (*logStmt) logStmtNode() {}

// Kind returns KindLogStmt.
func (*logStmt) Kind() NodeKind { return KindLogStmt }

// Span returns the source span of the log statement.
func (l *logStmt) Span() Span { return l.nodeSpan }

func (l *logStmt) KindText() string   { return l.kindText }
func (l *logStmt) KindSpan() Span     { return l.kindSpan }
func (l *logStmt) KindTokIdx() int    { return l.kindTokIdx }
func (l *logStmt) KindIsIdent() bool  { return l.kindIsIdent }
func (l *logStmt) KindIsString() bool { return l.kindIsString }
func (l *logStmt) Level() Expr        { return l.level }
func (l *logStmt) ThenLevel() Expr    { return l.thenLevel }
func (l *logStmt) Group() Expr        { return l.group }
func (l *logStmt) Format() Expr       { return l.format }
func (l *logStmt) Args() []Expr       { return l.args }
