// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import "github.com/timoschenko/dmltools/pkg/dmlast"

type resolvedValue struct {
	Symbol    *Symbol
	OwnerFile *workspaceFile
	TypeExpr  dmlast.TypeExpr
	TypeScope *Scope
	TypeFile  *workspaceFile
}
