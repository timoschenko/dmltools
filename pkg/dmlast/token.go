// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Token represents a lexical token in a parsed DML source file.
type Token struct {
	kind    TokenKind
	channel TokenChannel
	text    string
	span    Span
	index   int
	line    int // 1-based
	column  int // 1-based rune column
}

// Kind returns the token classification.
func (t Token) Kind() TokenKind { return t.kind }

// Channel returns the lexer channel that produced the token.
func (t Token) Channel() TokenChannel { return t.channel }

// Text returns the raw source text of the token.
func (t Token) Text() string { return t.text }

// Span returns the UTF-8 byte span of the token.
func (t Token) Span() Span { return t.span }

// Index returns the 0-based token index in the file token slice.
func (t Token) Index() int { return t.index }

// Line returns the 1-based start line number.
func (t Token) Line() int { return t.line }

// Column returns the 1-based start rune column.
func (t Token) Column() int { return t.column }
