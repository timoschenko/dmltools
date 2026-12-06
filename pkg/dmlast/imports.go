// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import "github.com/timoschenko/dmltools/pkg/dmlex"

// SupportedDmlVersion is the DML language version targeted by the parser.
const SupportedDmlVersion = dmlex.SupportedDmlVersion

// CollectImports returns all top-level ImportDecl nodes in f in source order,
// including imports nested inside top-level #if / #else directives.
func CollectImports(f File) []ImportDecl {
	if f == nil {
		return nil
	}
	var out []ImportDecl
	collectImportsFromDecls(f.Decls(), &out)
	return out
}

func collectImportsFromDecls(decls []Decl, out *[]ImportDecl) {
	for _, d := range decls {
		switch node := d.(type) {
		case ImportDecl:
			if node != nil {
				*out = append(*out, node)
			}
		case IfDecl:
			collectImportsFromIfDecl(node, out)
		}
	}
}

func collectImportsFromIfDecl(decl IfDecl, out *[]ImportDecl) {
	if decl == nil {
		return
	}
	collectImportsFromDecls(decl.Then(), out)
	if decl.ElseIf() != nil {
		collectImportsFromIfDecl(decl.ElseIf(), out)
	}
	collectImportsFromDecls(decl.Else(), out)
}

// ResolveImportPath resolves a DML import path according to dmlc search rules.
func ResolveImportPath(
	importingPath string,
	impName string,
	searchDirs []string,
	isRegularFile func(string) bool,
) (string, bool) {
	return dmlex.ResolveImportPath(
		importingPath,
		impName,
		searchDirs,
		isRegularFile,
	)
}
