// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Token represents a lexical token in a parsed DML source file.
type Token struct {
	Kind    TokenKind
	Channel TokenChannel
	Text    string
	Span    Span
	Index   int
	Line    int // 1-based
	Column  int // 1-based rune column
}
