// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// ParseMode controls how much of the DML parse tree is lowered into AST nodes.
type ParseMode uint8

const (
	// ParseFull lowers all declarations, statements, expressions, types,
	// doc comments, and the full token stream.
	ParseFull ParseMode = iota
	// ParseDeclsOnly lowers file headers, declarations, doc comments, and
	// composite type members while skipping method bodies and File.Tokens().
	ParseDeclsOnly
	// ParseImportsOnly lowers only the file version, device directive, and
	// top-level import declarations (including inside #if / #else blocks).
	ParseImportsOnly
)
