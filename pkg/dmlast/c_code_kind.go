// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// CCodeKind identifies embedded C code block directives.
type CCodeKind uint8

const (
	CCodeHeader CCodeKind = iota
	CCodeHeader2
	CCodeFooter
)
