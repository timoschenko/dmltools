// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"
	"maps"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

type referenceFinder struct {
	nav *navContext
}

// FindReferences locates all references to the symbol or import at pos across
// the file or workspace, optionally including declarations.
func FindReferences(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	pos protocol.Position,
	includeDeclaration bool,
) ([]protocol.Location, error) {
	return findReferences(
		ctx,
		fsCache,
		uriStr,
		workspaceRoot,
		nil,
		pos,
		includeDeclaration,
	)
}

func findReferences(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	cfg *Config,
	pos protocol.Position,
	includeDeclaration bool,
) ([]protocol.Location, error) {
	return withNavContext(
		ctx,
		fsCache,
		uriStr,
		workspaceRoot,
		cfg,
		func(nc *navContext) ([]protocol.Location, error) {
			rf := referenceFinder{nav: nc}
			return rf.findReferencesAt(nc.rootFile, pos, includeDeclaration)
		},
	)
}

func (r referenceFinder) findReferencesAt(
	wf *workspaceFile,
	pos protocol.Position,
	includeDeclaration bool,
) ([]protocol.Location, error) {
	target := r.nav.locateCursor(wf, pos)
	if target == nil {
		return nil, nil
	}

	if target.kind == targetImport {
		return r.findImportReferences(wf, target.imp)
	}

	sym, symFile := r.nav.resolveTargetSymbol(wf, target)
	if sym == nil || sym.Name == "" || !sym.HasSourceLocation() {
		return nil, nil
	}

	// Fast path: strictly lexical method/block locals never leave the file.
	if sym.IsLexicalLocal() {
		family := map[symbolKey]*Symbol{makeSymbolKey(sym): sym}
		locs := r.scanFileReferences(wf, sym.Name, family, false)
		if includeDeclaration {
			locs = append(locs, sym.Location())
		}
		return []protocol.Location(dedupAndSortLocations(locs)), nil
	}

	ws, err := r.nav.ensureWorkspace()
	if err != nil {
		return nil, err
	}

	family := r.buildReferenceFamily(ws, sym, symFile)
	allowDefaultKeyword := sym.Kind == SymbolKindMethod

	var cone map[string]struct{}
	addConeForFile := func(wf *workspaceFile) {
		if wf == nil {
			return
		}
		subCone := ws.reverseImportCone(wf.CanonPath)
		if cone == nil {
			cone = subCone
			return
		}
		maps.Copy(cone, subCone)
	}
	addConeForFile(symFile)
	seenFamilyURIs := make(map[string]struct{})
	for _, famSym := range family {
		if famSym == nil || famSym.URI == "" {
			continue
		}
		uriKey := string(famSym.URI)
		if _, seen := seenFamilyURIs[uriKey]; seen {
			continue
		}
		seenFamilyURIs[uriKey] = struct{}{}
		if f, err := r.nav.getFile(uriKey); err == nil {
			addConeForFile(f)
		}
	}

	candidateFiles := ws.filesInSetOrAll(cone)

	var locs []protocol.Location
	for _, candWF := range candidateFiles {
		if err := r.nav.ctx.Err(); err != nil {
			return nil, err
		}
		if candWF.AST == nil || candWF.AST.IsDML12() {
			continue
		}
		if !fileContainsTokenName(candWF.AST, sym.Name) &&
			(!allowDefaultKeyword ||
				!fileContainsTokenName(candWF.AST, "default")) {
			continue
		}
		locs = append(
			locs,
			r.scanFileReferences(
				candWF,
				sym.Name,
				family,
				allowDefaultKeyword,
			)...,
		)
	}

	if includeDeclaration {
		for _, famSym := range family {
			locs = append(locs, famSym.Location())
		}
	}

	return []protocol.Location(dedupAndSortLocations(locs)), nil
}

func (r referenceFinder) findImportReferences(
	wf *workspaceFile,
	imp ImportInfo,
) ([]protocol.Location, error) {
	targetURI, ok := resolveImportPath(
		r.nav.fsCache,
		string(wf.URI),
		r.nav.workspaceRoot,
		r.nav.config,
		imp.Path,
	)
	if !ok {
		return nil, nil
	}
	targetCanon, err := CanonicalPath(string(targetURI))
	if err != nil {
		return nil, nil
	}

	ws, err := r.nav.ensureWorkspace()
	if err != nil {
		return nil, err
	}

	var locs []protocol.Location
	for _, p := range ws.reverseImports[targetCanon] {
		if err := r.nav.ctx.Err(); err != nil {
			return nil, err
		}
		candWF := ws.files[p]
		if candWF == nil || candWF.Symbols == nil {
			continue
		}
		for _, candImp := range candWF.Symbols.Imports {
			resolved, ok := resolveImportPath(
				r.nav.fsCache,
				string(candWF.URI),
				r.nav.workspaceRoot,
				r.nav.config,
				candImp.Path,
			)
			if !ok {
				continue
			}
			canon, err := CanonicalPath(string(resolved))
			if err != nil {
				continue
			}
			if canon == targetCanon {
				locs = append(locs, protocol.Location{
					URI:   candWF.URI,
					Range: candImp.Range,
				})
			}
		}
	}
	return []protocol.Location(dedupAndSortLocations(locs)), nil
}

func fileContainsTokenName(file dmlast.File, name string) bool {
	if file == nil || name == "" {
		return false
	}
	tokens := file.Tokens()
	for i := range tokens {
		if tokens[i].Text() == name {
			return true
		}
	}
	return false
}

func addContainerMemberDecls(
	container *Symbol,
	name string,
	kind SymbolKind,
	family map[symbolKey]*Symbol,
) {
	for _, mem := range containerMemberDecls(container, name, kind) {
		family[makeSymbolKey(mem)] = mem
	}
}

func (r referenceFinder) templateFamilyRoots(
	sym *Symbol,
	symFile *workspaceFile,
) []*Symbol {
	if sym == nil {
		return nil
	}
	owner := sym.Parent
	if owner == nil && symFile != nil && symFile.Symbols != nil {
		owner = symFile.Symbols.DeviceOrGlobalSymbol()
	}
	if owner == nil {
		return nil
	}

	var baseTemplates []*Symbol
	r.nav.inheritance().walkInheritedContainers(
		owner,
		symFile,
		walkOnce,
		func(container *Symbol, _ *workspaceFile, _ int) bool {
			if container.Kind == SymbolKindTemplate &&
				len(containerMemberDecls(container, sym.Name, sym.Kind)) > 0 {
				baseTemplates = append(baseTemplates, container)
			}
			return true
		},
	)
	if len(baseTemplates) == 0 && owner.Kind == SymbolKindTemplate {
		return []*Symbol{owner}
	}
	return baseTemplates
}

func (r referenceFinder) buildReferenceFamily(
	ws *workspaceIndex,
	sym *Symbol,
	symFile *workspaceFile,
) map[symbolKey]*Symbol {
	family := map[symbolKey]*Symbol{
		makeSymbolKey(sym): sym,
	}

	impl := implementationResolver{nav: r.nav}
	inh := r.nav.inheritance()

	switch sym.Kind {
	case SymbolKindMethod, SymbolKindParam:
		addContainerMemberDecls(sym.Parent, sym.Name, sym.Kind, family)

		seenRoots := make(map[symbolKey]struct{})
		var rootQueue []*Symbol
		enqueueRoot := func(t *Symbol) {
			if t == nil {
				return
			}
			k := makeSymbolKey(t)
			if _, ok := seenRoots[k]; ok {
				return
			}
			seenRoots[k] = struct{}{}
			rootQueue = append(rootQueue, t)
		}

		for _, rt := range r.templateFamilyRoots(sym, symFile) {
			enqueueRoot(rt)
		}

		for len(rootQueue) > 0 {
			if r.nav.ctx.Err() != nil {
				break
			}
			rootTmpl := rootQueue[0]
			rootQueue = rootQueue[1:]

			addContainerMemberDecls(rootTmpl, sym.Name, sym.Kind, family)
			tmplFile := r.nav.fileForSymbol(rootTmpl, symFile)
			impls := impl.collectTemplateImplementers(ws, rootTmpl, tmplFile)
			impls.forEachContainer(func(c *Symbol) {
				decls := containerMemberDecls(c, sym.Name, sym.Kind)
				for _, mem := range decls {
					family[makeSymbolKey(mem)] = mem
					memFile := r.nav.fileForSymbol(mem, symFile)
					for _, rt := range r.templateFamilyRoots(mem, memFile) {
						enqueueRoot(rt)
					}
				}
			})
		}

		var inEachRoots []*InEachBlock
		if sym.Parent != nil && sym.Parent.IsInEach {
			parentFile := r.nav.fileForSymbol(sym.Parent, symFile)
			if blk := findInEachBlockForSymbol(
				sym.Parent,
				parentFile,
			); blk != nil {
				inEachRoots = append(inEachRoots, blk)
			}
		} else if sym.Parent != nil && sym.Parent.Kind == SymbolKindObject &&
			!sym.Parent.IsInEach {
			parentFile := r.nav.fileForSymbol(sym.Parent, symFile)
			_, blocks := inh.effectiveTemplatesForSymbol(sym.Parent, parentFile)
			for _, blk := range blocks {
				if len(
					containerMemberDecls(blk.Symbol, sym.Name, sym.Kind),
				) > 0 {
					inEachRoots = append(inEachRoots, blk)
				}
			}
		}
		for _, blk := range inEachRoots {
			addContainerMemberDecls(blk.Symbol, sym.Name, sym.Kind, family)
			blkFile := r.nav.fileForSymbol(blk.Symbol, symFile)
			for _, obj := range impl.collectInEachImplementers(
				ws,
				blk,
				blkFile,
			) {
				addContainerMemberDecls(obj, sym.Name, sym.Kind, family)
			}
		}

	case SymbolKindStruct, SymbolKindTypedef, SymbolKindExtern:
		if sym.DefScope != nil && sym.DefScope.Kind != ScopeGlobal {
			break
		}
		files := ws.filesInConeOrAll(symFile)
		for _, wf := range files {
			if r.nav.ctx.Err() != nil {
				break
			}
			if wf.Symbols.GlobalScope == nil {
				continue
			}
			for _, cand := range wf.Symbols.GlobalScope.Decls[sym.Name] {
				if cand.Kind == sym.Kind {
					family[makeSymbolKey(cand)] = cand
				}
			}
		}
	}

	return family
}

func (r referenceFinder) scanFileReferences(
	wf *workspaceFile,
	targetName string,
	family map[symbolKey]*Symbol,
	allowDefaultKeyword bool,
) []protocol.Location {
	if wf == nil || wf.AST == nil || wf.Symbols == nil ||
		wf.Inspector == nil {
		return nil
	}

	var locs []protocol.Location
	src := wf.AST.Source()

	scopeForPos := func(pos protocol.Position) *Scope {
		if wf.Symbols.GlobalScope == nil {
			return nil
		}
		if sc := wf.Symbols.GlobalScope.EnclosingScope(pos); sc != nil {
			return sc
		}
		return wf.Symbols.GlobalScope
	}

	inh := r.nav.inheritance()
	checkDefaultRef := func(scopeSpan, reportSpan dmlast.Span) {
		reportRange := toProtoRange(src, reportSpan)
		sc := scopeForPos(reportRange.Start)
		if scopeSpan != reportSpan {
			sc = scopeForPos(toProtoRange(src, scopeSpan).Start)
		}
		defSym, _ := inh.resolveDefaultTarget(sc, wf)
		if defSym != nil {
			if _, ok := family[makeSymbolKey(defSym)]; ok {
				locs = append(locs, protocol.Location{
					URI:   wf.URI,
					Range: reportRange,
				})
			}
		}
	}

	kinds := []dmlast.NodeKind{dmlast.KindIdent}
	if allowDefaultKeyword {
		kinds = append(kinds, dmlast.KindKeywordExpr, dmlast.KindMemberExpr)
	}

	for cur := range wf.Inspector.Root().Preorder(kinds...) {
		switch nd := cur.Node().(type) {
		case dmlast.Ident:
			if nd.Name() != targetName || nd.IsPlaceholder() {
				continue
			}
			rng := toProtoRange(src, nd.Span())
			if _, isDecl := wf.Symbols.ByNameRange[rng]; isDecl {
				continue
			}
			sc := scopeForPos(rng.Start)
			parentCur, hasParent := cur.Parent()
			var parent dmlast.Node
			if hasParent {
				parent = parentCur.Node()
			}
			t := classifyNonDeclIdentTarget(
				parent,
				nd,
				sc,
				func() (dmlast.Cursor, bool) {
					return parentCur, hasParent
				},
			)
			if t == nil {
				continue
			}
			resolvedSym, _ := r.nav.resolveTargetSymbol(wf, t)
			if resolvedSym != nil {
				if _, ok := family[makeSymbolKey(resolvedSym)]; ok {
					locs = append(locs, protocol.Location{
						URI:   wf.URI,
						Range: rng,
					})
				}
			}

		case dmlast.KeywordExpr:
			if nd.TokenKind() == dmlast.TokenDefault {
				checkDefaultRef(nd.Span(), nd.Span())
			}

		case dmlast.MemberExpr:
			if nd.MemberKeyword() == dmlast.TokenDefault {
				sp := nd.Span()
				tokens := wf.AST.Tokens()
				if tokIdx := nd.MemberTokIdx(); tokIdx >= 0 &&
					tokIdx < len(tokens) {
					sp = tokens[tokIdx].Span()
				}
				checkDefaultRef(nd.Span(), sp)
			}
		}
	}

	return locs
}
