// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"

	"go.lsp.dev/protocol"
)

type declarationResolver struct {
	nav *navContext
}

// ResolveDeclaration finds the declaration location(s) for the symbol at pos.
// For template/object methods and params, it traverses base templates to find
// abstract (`shared` / untyped / typed) or `default` declarations, and for
// structs/externs it locates forward or `extern` declarations, falling back to
// ResolveDefinition when no distinct declaration exists.
func ResolveDeclaration(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	pos protocol.Position,
) (protocol.LocationSlice, error) {
	return resolveDeclaration(ctx, fsCache, uriStr, workspaceRoot, nil, pos)
}

func resolveDeclaration(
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
			r := declarationResolver{nav: nc}
			return r.resolveDeclarationAt(nc.rootFile, pos), nil
		},
	)
}

func (r declarationResolver) resolveDeclarationAt(
	wf *workspaceFile,
	pos protocol.Position,
) protocol.LocationSlice {
	target := r.nav.locateCursor(wf, pos)
	if target == nil {
		return nil
	}
	def := definitionResolver{nav: r.nav}
	if target.kind == targetImport || target.kind == targetIsKeyword {
		return def.resolveDefinitionTarget(wf, target)
	}

	sym, symFile := r.nav.resolveTargetSymbol(wf, target)
	if sym == nil {
		return nil
	}

	if sym.Kind == SymbolKindMethod || sym.Kind == SymbolKindParam {
		decls := r.findTemplateMemberDeclarations(sym, symFile)
		if len(decls) > 0 {
			return decls
		}
	}

	if sym.Kind == SymbolKindStruct || sym.Kind == SymbolKindTypedef ||
		sym.Kind == SymbolKindExtern {
		if fwd := r.findForwardOrExternDecls(sym, symFile); len(fwd) > 0 {
			return fwd
		}
	}

	return def.resolveDefinitionTarget(wf, target)
}

func (r declarationResolver) findTemplateMemberDeclarations(
	sym *Symbol,
	symFile *workspaceFile,
) protocol.LocationSlice {
	if sym == nil || sym.Name == "" {
		return nil
	}
	owner := sym.Parent
	if owner == nil && symFile != nil && symFile.Symbols != nil {
		owner = symFile.Symbols.DeviceOrGlobalSymbol()
	}
	if owner == nil {
		return nil
	}

	type candidate struct {
		sym   *Symbol
		depth int
	}

	var candidates []candidate
	if sym.IsDefinition {
		symKey := makeSymbolKey(sym)
		for _, mem := range containerMemberDecls(owner, sym.Name, sym.Kind) {
			if makeSymbolKey(mem) == symKey {
				continue
			}
			if !mem.IsDefinition || (!sym.IsDefault && mem.IsDefault) {
				candidates = append(candidates, candidate{
					sym:   mem,
					depth: 0,
				})
			}
		}
	}

	r.nav.inheritance().walkInheritedContainers(
		owner,
		symFile,
		walkMaxDepth,
		func(container *Symbol, _ *workspaceFile, depth int) bool {
			for _, mem := range containerMemberDecls(
				container,
				sym.Name,
				sym.Kind,
			) {
				if makeSymbolKey(mem) != makeSymbolKey(sym) {
					candidates = append(candidates, candidate{
						sym:   mem,
						depth: depth,
					})
				}
			}
			return true
		},
	)

	if len(candidates) == 0 {
		return nil
	}

	// Prefer root-most abstract (non-definition) declarations first.
	maxAbstractDepth := -1
	for _, c := range candidates {
		if !c.sym.IsDefinition && c.depth > maxAbstractDepth {
			maxAbstractDepth = c.depth
		}
	}
	if maxAbstractDepth >= 0 {
		var locs []protocol.Location
		for _, c := range candidates {
			if !c.sym.IsDefinition && c.depth == maxAbstractDepth {
				locs = append(locs, c.sym.Location())
			}
		}
		return dedupAndSortLocations(locs)
	}

	// Next, prefer root-most `default` declarations.
	maxDefaultDepth := -1
	for _, c := range candidates {
		if c.sym.IsDefault && c.depth > maxDefaultDepth {
			maxDefaultDepth = c.depth
		}
	}
	if maxDefaultDepth >= 0 {
		var locs []protocol.Location
		for _, c := range candidates {
			if c.sym.IsDefault && c.depth == maxDefaultDepth {
				locs = append(locs, c.sym.Location())
			}
		}
		return dedupAndSortLocations(locs)
	}

	return nil
}

func (r declarationResolver) findForwardOrExternDecls(
	sym *Symbol,
	symFile *workspaceFile,
) protocol.LocationSlice {
	if sym == nil || sym.Name == "" {
		return nil
	}
	files := r.nav.unitFilesFor(symFile)

	var locs []protocol.Location
	for _, wf := range files {
		if wf.Symbols == nil || wf.Symbols.GlobalScope == nil {
			continue
		}
		for _, cand := range wf.Symbols.GlobalScope.Decls[sym.Name] {
			if cand.Kind != sym.Kind {
				continue
			}
			if (cand.IsForward || cand.IsExtern) && !cand.IsDefinition {
				locs = append(locs, cand.Location())
			}
		}
	}
	return dedupAndSortLocations(locs)
}
