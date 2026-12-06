// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"
	"slices"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

type implementationResolver struct {
	nav *navContext
}

// ResolveImplementation finds concrete implementations across the workspace for
// templates, template methods/params, and interfaces at pos.
func ResolveImplementation(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	pos protocol.Position,
) (protocol.LocationSlice, error) {
	return resolveImplementation(
		ctx,
		fsCache,
		uriStr,
		workspaceRoot,
		nil,
		pos,
	)
}

func resolveImplementation(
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
			r := implementationResolver{nav: nc}
			return r.resolveImplementationAt(nc.rootFile, pos)
		},
	)
}

func (r implementationResolver) resolveImplementationAt(
	wf *workspaceFile,
	pos protocol.Position,
) (protocol.LocationSlice, error) {
	target := r.nav.locateCursor(wf, pos)
	if target == nil || target.kind == targetImport {
		return nil, nil
	}

	if target.kind == targetIsKeyword {
		ws, err := r.nav.ensureWorkspace()
		if err != nil {
			return nil, err
		}
		var locs []protocol.Location
		for _, id := range target.isTemplates {
			if err := r.nav.ctx.Err(); err != nil {
				return nil, err
			}
			name, ok := validIdentName(id)
			if !ok {
				continue
			}
			if tSym, tFile := r.nav.lookupTemplate(name, wf); tSym != nil {
				locs = append(
					locs,
					r.implementationsOfTemplate(ws, tSym, tFile)...,
				)
			}
		}
		return dedupAndSortLocations(locs), nil
	}

	sym, symFile := r.nav.resolveTargetSymbol(wf, target)
	if sym == nil {
		return nil, nil
	}

	switch sym.Kind {
	case SymbolKindTemplate:
		ws, err := r.nav.ensureWorkspace()
		if err != nil {
			return nil, err
		}
		return dedupAndSortLocations(
			r.implementationsOfTemplate(ws, sym, symFile),
		), nil

	case SymbolKindObject:
		if sym.ObjectKind == dmlast.ObjectInterface && sym.Name != "" {
			ws, err := r.nav.ensureWorkspace()
			if err != nil {
				return nil, err
			}
			return dedupAndSortLocations(
				r.implementationsOfInterface(ws, sym.Name, symFile),
			), nil
		}
		return nil, nil

	case SymbolKindMethod, SymbolKindParam:
		if sym.Parent == nil ||
			(sym.Parent.Kind != SymbolKindTemplate && !sym.Parent.IsInEach) {
			return nil, nil
		}
		ws, err := r.nav.ensureWorkspace()
		if err != nil {
			return nil, err
		}
		return dedupAndSortLocations(
			r.implementationsOfMember(ws, sym, symFile),
		), nil
	}

	return nil, nil
}

func (r implementationResolver) implementationsOfInterface(
	ws *workspaceIndex,
	ifaceName string,
	declFile *workspaceFile,
) []protocol.Location {
	files := ws.filesInConeOrAll(declFile)
	var locs []protocol.Location
	for _, wf := range files {
		if r.nav.ctx.Err() != nil {
			return locs
		}
		for _, implSym := range wf.Symbols.Implements[ifaceName] {
			locs = append(locs, implSym.Location())
		}
	}
	return locs
}

func (r implementationResolver) collectTemplateImplementers(
	ws *workspaceIndex,
	targetTmpl *Symbol,
	targetFile *workspaceFile,
) implementerSet {
	var res implementerSet
	if targetTmpl == nil || targetTmpl.Name == "" {
		return res
	}

	targetKey := makeSymbolKey(targetTmpl)
	matchingTmplNames := map[string]struct{}{targetTmpl.Name: {}}
	matchingTmplKeys := map[symbolKey]struct{}{targetKey: {}}

	// Candidate files within the target template's compilation-unit cone.
	candidateFiles := ws.filesInConeOrAll(targetFile)

	// Fixed-point expansion over sub-templates that inherit matchingTmplKeys.
	addedTmpl := make(map[symbolKey]struct{})
	for {
		if r.nav.ctx.Err() != nil {
			return res
		}
		progressed := false
		for _, wf := range candidateFiles {
			for _, tSym := range wf.Symbols.Templates {
				key := makeSymbolKey(tSym)
				if key == targetKey {
					continue
				}
				if _, already := addedTmpl[key]; already {
					continue
				}
				inheritsTarget := false
				for _, baseName := range tSym.Templates {
					if _, ok := matchingTmplNames[baseName]; !ok {
						continue
					}
					resolved, _ := r.nav.lookupTemplate(baseName, wf)
					if resolved == nil {
						continue
					}
					if _, match := matchingTmplKeys[makeSymbolKey(resolved)]; match {
						inheritsTarget = true
						break
					}
				}
				if inheritsTarget {
					addedTmpl[key] = struct{}{}
					matchingTmplNames[tSym.Name] = struct{}{}
					matchingTmplKeys[key] = struct{}{}
					res.templates = append(res.templates, tSym)
					progressed = true
				}
			}
		}
		if !progressed {
			break
		}
	}

	// Collect objects and `in each` blocks matching targetTmpl or any sub-template.
	seenObj := make(map[symbolKey]struct{})
	seenBlock := make(map[*InEachBlock]struct{})
	inh := r.nav.inheritance()
	for _, wf := range candidateFiles {
		if r.nav.ctx.Err() != nil {
			return res
		}
		for _, blk := range wf.Symbols.InEachBlocks {
			for _, tName := range blk.Templates {
				if _, ok := matchingTmplNames[tName]; !ok {
					continue
				}
				resolved, _ := r.nav.lookupTemplate(tName, wf)
				if resolved == nil {
					continue
				}
				if _, match := matchingTmplKeys[makeSymbolKey(resolved)]; match {
					if _, seen := seenBlock[blk]; !seen {
						seenBlock[blk] = struct{}{}
						res.inEachBlocks = append(res.inEachBlocks, blk)
					}
					break
				}
			}
		}
		for _, obj := range wf.Symbols.Objects {
			effSet, _ := inh.effectiveTemplatesForSymbol(obj, wf)
			if _, ok := effSet[targetTmpl.Name]; !ok {
				continue
			}
			if resolved, _ := r.nav.lookupTemplate(
				targetTmpl.Name,
				wf,
			); resolved != nil && makeSymbolKey(resolved) != targetKey {
				continue
			}
			key := makeSymbolKey(obj)
			if _, seen := seenObj[key]; !seen {
				seenObj[key] = struct{}{}
				res.objects = append(res.objects, obj)
			}
		}
	}

	return res
}

func findInEachBlockForSymbol(
	sym *Symbol,
	wf *workspaceFile,
) *InEachBlock {
	if sym == nil || wf == nil || wf.Symbols == nil {
		return nil
	}
	for _, blk := range wf.Symbols.InEachBlocks {
		if blk.Symbol == sym {
			return blk
		}
		if blk.Symbol != nil && blk.URI == sym.URI &&
			blk.FullRange == sym.FullRange {
			return blk
		}
	}
	return nil
}

func (r implementationResolver) collectInEachImplementers(
	ws *workspaceIndex,
	blk *InEachBlock,
	blkFile *workspaceFile,
) []*Symbol {
	if ws == nil || blk == nil || blkFile == nil {
		return nil
	}
	var candidateFiles []*workspaceFile
	isConcreteOwner := blk.OwnerScope != nil &&
		blk.OwnerScope.Kind == ScopeObject &&
		blk.OwnerScope.Owner != nil &&
		blk.OwnerScope.Owner.Kind == SymbolKindObject &&
		!blk.OwnerScope.Owner.IsInEach
	if isConcreteOwner {
		candidateFiles = []*workspaceFile{blkFile}
	} else {
		candidateFiles = ws.filesInCone(blkFile.CanonPath)
	}

	var out []*Symbol
	seenObj := make(map[symbolKey]struct{})
	inh := r.nav.inheritance()
	for _, wf := range candidateFiles {
		if r.nav.ctx.Err() != nil {
			return out
		}
		for _, obj := range wf.Symbols.Objects {
			_, blocks := inh.effectiveTemplatesForSymbol(obj, wf)
			if !slices.Contains(blocks, blk) {
				continue
			}
			key := makeSymbolKey(obj)
			if _, seen := seenObj[key]; !seen {
				seenObj[key] = struct{}{}
				out = append(out, obj)
			}
		}
	}
	return out
}

func (r implementationResolver) implementationsOfTemplate(
	ws *workspaceIndex,
	targetTmpl *Symbol,
	targetFile *workspaceFile,
) []protocol.Location {
	impls := r.collectTemplateImplementers(ws, targetTmpl, targetFile)
	locs := make(
		[]protocol.Location,
		0,
		len(impls.templates)+len(impls.objects)+len(impls.inEachBlocks),
	)
	for _, t := range impls.templates {
		locs = append(locs, t.Location())
	}
	for _, obj := range impls.objects {
		locs = append(locs, obj.Location())
	}
	for _, blk := range impls.inEachBlocks {
		locs = append(locs, protocol.Location{
			URI:   blk.URI,
			Range: blk.TemplatesSpan,
		})
	}
	return locs
}

func (r implementationResolver) implementationsOfMember(
	ws *workspaceIndex,
	sym *Symbol,
	symFile *workspaceFile,
) []protocol.Location {
	if sym == nil || sym.Parent == nil {
		return nil
	}
	owner := sym.Parent
	startKey := makeSymbolKey(sym)

	var locs []protocol.Location
	appendDefOverrides := func(container *Symbol) {
		for _, mem := range containerMemberDecls(
			container,
			sym.Name,
			sym.Kind,
		) {
			if !mem.IsDefinition || makeSymbolKey(mem) == startKey {
				continue
			}
			locs = append(locs, mem.Location())
		}
	}

	switch {
	case owner.Kind == SymbolKindTemplate:
		if !sym.IsDefinition {
			appendDefOverrides(owner)
		}
		ownerFile := r.nav.fileForSymbol(owner, symFile)
		impls := r.collectTemplateImplementers(ws, owner, ownerFile)
		impls.forEachContainer(appendDefOverrides)

	case owner.IsInEach:
		ownerFile := r.nav.fileForSymbol(owner, symFile)
		if blk := findInEachBlockForSymbol(owner, ownerFile); blk != nil {
			for _, obj := range r.collectInEachImplementers(
				ws,
				blk,
				ownerFile,
			) {
				appendDefOverrides(obj)
			}
		}
	}

	return locs
}
