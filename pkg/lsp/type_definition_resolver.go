// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

type typeDefinitionResolver struct {
	nav *navContext
}

// ResolveTypeDefinition locates the type definition (typedef, struct, union,
// layout, bitfields, or applied template(s)) for the symbol or expression at
// pos.
func ResolveTypeDefinition(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	pos protocol.Position,
) (protocol.LocationSlice, error) {
	return resolveTypeDefinition(
		ctx,
		fsCache,
		uriStr,
		workspaceRoot,
		nil,
		pos,
	)
}

func resolveTypeDefinition(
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
			r := typeDefinitionResolver{nav: nc}
			return r.resolveTypeDefinitionAt(nc.rootFile, pos), nil
		},
	)
}

func (r typeDefinitionResolver) resolveTypeDefinitionAt(
	wf *workspaceFile,
	pos protocol.Position,
) protocol.LocationSlice {
	target := r.nav.locateCursor(wf, pos)
	if target == nil || target.kind == targetImport {
		return nil
	}

	visited := make(map[symbolKey]struct{})

	switch target.kind {
	case targetTypeRef, targetTypeExpr:
		return r.locationsForTypeExpr(
			target.typeExpr,
			target.scope,
			wf,
			visited,
		)

	case targetTemplateRef:
		if sym, _ := r.nav.lookupTemplate(target.name, wf); sym != nil &&
			sym.HasSourceLocation() {
			return protocol.LocationSlice{sym.Location()}
		}
		return nil

	case targetIsKeyword:
		return r.nav.locationsForTemplateNames(
			identNames(target.isTemplates),
			wf,
			true,
		)
	}

	sym, symFile := r.nav.resolveTargetSymbol(wf, target)
	if sym == nil {
		return nil
	}
	return r.typeLocationsForSymbol(sym, symFile, visited)
}

func (r typeDefinitionResolver) templatesForObjectOrTemplate(
	sym *Symbol,
	ownerFile *workspaceFile,
) protocol.LocationSlice {
	if sym == nil {
		return nil
	}
	names := sym.Templates
	if sym.Kind == SymbolKindObject && sym.IsDevice && ownerFile != nil {
		unitFiles := r.nav.unitFilesFor(ownerFile)
		merged := make([]string, 0, len(names)+len(unitFiles))
		merged = append(merged, names...)
		for _, f := range unitFiles {
			if f != nil && f.Symbols != nil {
				merged = append(merged, f.Symbols.DeviceTemplates...)
			}
		}
		names = merged
	}
	return r.nav.locationsForTemplateNames(names, ownerFile, false)
}

func (r typeDefinitionResolver) typeLocationsForSymbol(
	sym *Symbol,
	ownerFile *workspaceFile,
	visited map[symbolKey]struct{},
) protocol.LocationSlice {
	if sym == nil {
		return nil
	}

	switch sym.Kind {
	case SymbolKindObject, SymbolKindTemplate:
		return r.templatesForObjectOrTemplate(sym, ownerFile)

	case SymbolKindStruct:
		if !sym.HasSourceLocation() {
			return nil
		}
		return protocol.LocationSlice{sym.Location()}

	case SymbolKindTypedef:
		if sym.TypeExpr == nil {
			if !sym.HasSourceLocation() {
				return nil
			}
			return protocol.LocationSlice{sym.Location()}
		}
		if locs := r.locationsForTypeExpr(
			sym.TypeExpr,
			sym.DefScope,
			ownerFile,
			visited,
		); len(locs) > 0 {
			return locs
		}
		return nil
	}

	if sym.EachTemplate != "" {
		tSym, _ := r.nav.lookupTemplate(sym.EachTemplate, ownerFile)
		if tSym != nil && tSym.HasSourceLocation() {
			return protocol.LocationSlice{tSym.Location()}
		}
		return nil
	}

	typeExpr, typeScope, typeFile := r.nav.expr().resolveEffectiveType(
		sym,
		ownerFile,
		visited,
	)
	if typeExpr == nil {
		return nil
	}
	if typeFile == nil {
		typeFile = ownerFile
	}
	return r.locationsForTypeExpr(typeExpr, typeScope, typeFile, visited)
}

func (r typeDefinitionResolver) locationsForTypeExpr(
	t dmlast.TypeExpr,
	scope *Scope,
	ownerFile *workspaceFile,
	visited map[symbolKey]struct{},
) protocol.LocationSlice {
	if t == nil {
		return nil
	}
	typeSym, typeFile, resolvedType := r.nav.expr().resolveTypeToSymbol(
		t,
		scope,
		ownerFile,
		visited,
		false,
	)
	if typeSym != nil {
		if typeSym.Kind == SymbolKindObject {
			return r.templatesForObjectOrTemplate(typeSym, typeFile)
		}
		if !typeSym.HasSourceLocation() {
			return nil
		}
		return protocol.LocationSlice{typeSym.Location()}
	}
	if resolvedType != nil && typeFile != nil && typeFile.AST != nil {
		if dmlast.IsCompositeType(resolvedType) &&
			resolvedType.Span().IsValid() {
			return protocol.LocationSlice{{
				URI:   typeFile.URI,
				Range: toProtoRange(typeFile.AST.Source(), resolvedType.Span()),
			}}
		}
	}
	return nil
}
