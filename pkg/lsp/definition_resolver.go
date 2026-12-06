// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"

	"go.lsp.dev/protocol"
)

type definitionResolver struct {
	nav *navContext
}

// ResolveDefinition finds target definition location(s) for a definition
// request at pos.
func ResolveDefinition(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	pos protocol.Position,
) (protocol.LocationSlice, error) {
	return resolveDefinition(ctx, fsCache, uriStr, workspaceRoot, nil, pos)
}

func resolveDefinition(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	cfg *Config,
	pos protocol.Position,
) (protocol.LocationSlice, error) {
	return withNavContext(
		ctx,
		fsCache,
		uriStr,
		workspaceRoot,
		cfg,
		func(nc *navContext) (protocol.LocationSlice, error) {
			r := definitionResolver{nav: nc}
			target := nc.locateCursor(nc.rootFile, pos)
			return r.resolveDefinitionTarget(nc.rootFile, target), nil
		},
	)
}

func (r definitionResolver) resolveDefinitionTarget(
	wf *workspaceFile,
	target *cursorTarget,
) protocol.LocationSlice {
	if target == nil {
		return nil
	}

	switch target.kind {
	case targetImport:
		targetURI, ok := resolveImportPath(
			r.nav.fsCache,
			string(wf.URI),
			r.nav.workspaceRoot,
			r.nav.config,
			target.imp.Path,
		)
		if !ok {
			return nil
		}
		return protocol.LocationSlice{{
			URI: targetURI,
			Range: protocol.Range{
				Start: protocol.Position{Line: 0, Character: 0},
				End:   protocol.Position{Line: 0, Character: 0},
			},
		}}

	case targetIsKeyword:
		return r.nav.locationsForTemplateNames(
			identNames(target.isTemplates),
			wf,
			true,
		)

	case targetDecl:
		if target.declSym != nil && target.declSym.IsForward &&
			target.declSym.Kind == SymbolKindStruct {
			if defSym, _ := r.nav.expr().lookupStructTag(
				target.declSym.Name,
				target.scope,
				wf,
			); defSym != nil && defSym.HasSourceLocation() {
				return protocol.LocationSlice{defSym.Location()}
			}
		}
		if target.declSym != nil && target.declSym.HasSourceLocation() {
			return protocol.LocationSlice{target.declSym.Location()}
		}
		return nil
	}

	sym, _ := r.nav.resolveTargetSymbol(wf, target)
	if sym == nil || !sym.HasSourceLocation() {
		return nil
	}
	return protocol.LocationSlice{sym.Location()}
}
