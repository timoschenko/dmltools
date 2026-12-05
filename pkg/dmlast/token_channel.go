// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// TokenChannel identifies which lexer channel produced a token.
type TokenChannel uint8

const (
	ChannelDefault TokenChannel = iota
	ChannelComment
	ChannelWhitespace
)
