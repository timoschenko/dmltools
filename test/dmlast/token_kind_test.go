// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestTokenKindString(t *testing.T) {
	cases := []struct {
		kind dmlast.TokenKind
		want string
	}{
		{dmlast.TokenUnknown, "unknown"},
		{dmlast.TokenEOF, "eof"},
		{dmlast.TokenUnderscore, "_"},
		{dmlast.TokenAfter, "after"},
		{dmlast.TokenDefaultNew, ":default"},
		{dmlast.TokenHashElse, "#else"},
		{dmlast.TokenLbraceNew, ":{"},
		{dmlast.TokenEllipsis, "..."},
		{dmlast.TokenNewAssign, ":="},
		{dmlast.TokenAdd, "+"},
		{dmlast.TokenDivAssign, "/="},
		{dmlast.TokenAltQuestion, "#?"},
		{dmlast.TokenAltColon, "#:"},
		{dmlast.TokenCommentBlock, "comment_block"},
	}
	for _, tc := range cases {
		if got := tc.kind.String(); got != tc.want {
			t.Errorf("%d.String() = %q, want %q", tc.kind, got, tc.want)
		}
	}
}
