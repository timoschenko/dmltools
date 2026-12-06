// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

type navContext struct {
	ctx                context.Context
	fsCache            *FsCache
	workspaceRoot      string
	config             *Config
	rootFile           *workspaceFile
	ws                 *workspaceIndex
	wsBuilt            bool
	fileCache          map[string]*workspaceFile
	fileByURI          map[uri.URI]*workspaceFile
	directImportsCache map[string][]*workspaceFile
	siblingsCache      map[string][]*workspaceFile
	fileInEachCache    map[string][]*InEachBlock
	effectiveTmplCache map[symbolKey]effectiveTmplResult
}

func withNavContext[T any](
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	cfg *Config,
	fn func(*navContext) (T, error),
) (T, error) {
	var zero T
	nc, err := newNavContext(ctx, fsCache, uriStr, workspaceRoot, cfg)
	if err != nil {
		return zero, err
	}
	if nc == nil || nc.rootFile == nil {
		return zero, nil
	}
	return fn(nc)
}

func newNavContext(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	cfg *Config,
) (*navContext, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rootWF, err := loadWorkspaceFile(ctx, fsCache, uriStr)
	if err != nil {
		return nil, err
	}
	if rootWF.AST != nil && rootWF.AST.IsDML12() {
		return nil, nil
	}
	return &navContext{
		ctx:           ctx,
		fsCache:       fsCache,
		workspaceRoot: workspaceRoot,
		config:        cfg,
		rootFile:      rootWF,
		fileCache: map[string]*workspaceFile{
			rootWF.CanonPath: rootWF,
		},
		fileByURI: map[uri.URI]*workspaceFile{
			rootWF.URI: rootWF,
		},
		directImportsCache: make(map[string][]*workspaceFile),
		siblingsCache:      make(map[string][]*workspaceFile),
		fileInEachCache:    make(map[string][]*InEachBlock),
		effectiveTmplCache: make(map[symbolKey]effectiveTmplResult),
	}, nil
}

func (n *navContext) inheritance() inheritanceResolver {
	return inheritanceResolver{nav: n}
}

func (n *navContext) expr() exprResolver {
	return exprResolver{nav: n}
}

func (n *navContext) ensureWorkspace() (*workspaceIndex, error) {
	if n.wsBuilt {
		return n.ws, nil
	}
	seed := ""
	if n.rootFile != nil {
		seed = n.rootFile.CanonPath
	}
	ws, err := buildWorkspaceIndex(
		n.ctx,
		n.fsCache,
		n.workspaceRoot,
		seed,
		n.config,
	)
	if err != nil {
		return nil, err
	}
	n.ws = ws
	n.wsBuilt = true
	maps.Copy(n.fileCache, ws.files)
	for _, wf := range ws.files {
		if wf != nil && wf.URI != "" {
			n.fileByURI[wf.URI] = wf
		}
	}
	clear(n.directImportsCache)
	clear(n.siblingsCache)
	return ws, nil
}

func (n *navContext) getFile(pathOrURI string) (*workspaceFile, error) {
	canon, err := CanonicalPath(pathOrURI)
	if err != nil {
		return nil, err
	}
	if wf, ok := n.fileCache[canon]; ok {
		return wf, nil
	}
	wf, err := loadWorkspaceFile(n.ctx, n.fsCache, canon)
	if err != nil {
		return nil, err
	}
	n.fileCache[canon] = wf
	if wf != nil && wf.URI != "" {
		n.fileByURI[wf.URI] = wf
	}
	return wf, nil
}

func (n *navContext) fileForSymbol(
	sym *Symbol,
	fallback *workspaceFile,
) *workspaceFile {
	if sym == nil || sym.URI == "" {
		return fallback
	}
	if fallback != nil && fallback.URI == sym.URI {
		return fallback
	}
	if wf, ok := n.fileByURI[sym.URI]; ok {
		return wf
	}
	if wf, err := n.getFile(string(sym.URI)); err == nil && wf != nil {
		return wf
	}
	return fallback
}

func (n *navContext) directImportsOf(
	ownerFile *workspaceFile,
) []*workspaceFile {
	if ownerFile == nil || ownerFile.Symbols == nil {
		return nil
	}
	if cached, ok := n.directImportsCache[ownerFile.CanonPath]; ok {
		return cached
	}
	if n.wsBuilt && n.ws != nil {
		res := n.ws.directImportClosure(ownerFile.CanonPath)
		n.directImportsCache[ownerFile.CanonPath] = res
		return res
	}
	visited := map[string]struct{}{ownerFile.CanonPath: {}}
	queue := []*workspaceFile{ownerFile}
	var out []*workspaceFile

	for len(queue) > 0 {
		if n.ctx.Err() != nil {
			return out
		}
		curr := queue[0]
		queue = queue[1:]
		for _, impCanon := range resolveFileImports(
			n.fsCache,
			curr,
			n.workspaceRoot,
			n.config,
		) {
			if _, seen := visited[impCanon]; seen {
				continue
			}
			visited[impCanon] = struct{}{}
			wf, err := n.getFile(impCanon)
			if err != nil || wf == nil || wf.Symbols == nil {
				continue
			}
			if wf.AST != nil && wf.AST.IsDML12() {
				continue
			}
			out = append(out, wf)
			queue = append(queue, wf)
		}
	}
	n.directImportsCache[ownerFile.CanonPath] = out
	return out
}

func (n *navContext) siblingFilesOf(ownerFile *workspaceFile) []*workspaceFile {
	if ownerFile == nil ||
		(ownerFile.Symbols != nil && ownerFile.Symbols.DeviceSymbol != nil) {
		return nil
	}
	if cached, ok := n.siblingsCache[ownerFile.CanonPath]; ok {
		return cached
	}
	ws, err := n.ensureWorkspace()
	if err != nil || ws == nil {
		return nil
	}
	res := ws.compilationUnitSiblings(ownerFile.CanonPath)
	n.siblingsCache[ownerFile.CanonPath] = res
	return res
}

func (n *navContext) unitFilesFor(
	ownerFile *workspaceFile,
) []*workspaceFile {
	if ownerFile == nil {
		return nil
	}
	directImports := n.directImportsOf(ownerFile)
	siblings := n.siblingFilesOf(ownerFile)
	files := make([]*workspaceFile, 0, 1+len(directImports)+len(siblings))
	files = append(files, ownerFile)
	files = append(files, directImports...)
	files = append(files, siblings...)
	return files
}

func (n *navContext) locateCursor(
	wf *workspaceFile,
	pos protocol.Position,
) *cursorTarget {
	return locateCursorTarget(n.fsCache, wf, pos)
}

func (n *navContext) lookupGlobalSymbol(
	name string,
	ownerFile *workspaceFile,
	filter func(*Symbol) bool,
) (*Symbol, *workspaceFile) {
	if name == "" {
		return nil, nil
	}
	matchInScope := func(wf *workspaceFile) (*Symbol, *workspaceFile) {
		if wf == nil || wf.Symbols == nil || wf.Symbols.GlobalScope == nil {
			return nil, nil
		}
		if filter == nil {
			if sym, ok := wf.Symbols.GlobalScope.Symbols[name]; ok {
				return sym, wf
			}
			return nil, nil
		}
		var first *Symbol
		for _, cand := range wf.Symbols.GlobalScope.Decls[name] {
			if !filter(cand) {
				continue
			}
			if cand.IsDefinition {
				return cand, wf
			}
			if first == nil {
				first = cand
			}
		}
		if first != nil {
			return first, wf
		}
		return nil, nil
	}
	searchFileAndImports := func(wf *workspaceFile) (*Symbol, *workspaceFile) {
		if sym, f := matchInScope(wf); sym != nil {
			return sym, f
		}
		for _, imp := range n.directImportsOf(wf) {
			if sym, f := matchInScope(imp); sym != nil {
				return sym, f
			}
		}
		return nil, nil
	}
	if sym, wf := searchFileAndImports(ownerFile); sym != nil {
		return sym, wf
	}
	if !n.wsBuilt && n.rootFile != nil && n.rootFile != ownerFile {
		if sym, wf := searchFileAndImports(n.rootFile); sym != nil {
			return sym, wf
		}
	}
	for _, sib := range n.siblingFilesOf(ownerFile) {
		if sym, wf := matchInScope(sib); sym != nil {
			return sym, wf
		}
	}
	return nil, nil
}

func (n *navContext) lookupScopedSymbol(
	name string,
	scope *Scope,
	ownerFile *workspaceFile,
	filter func(*Symbol) bool,
) (*Symbol, *workspaceFile) {
	if name == "" {
		return nil, nil
	}
	for sc := scope; sc != nil; sc = sc.Parent {
		for _, cand := range sc.Decls[name] {
			if filter == nil || filter(cand) {
				return cand, n.fileForSymbol(cand, ownerFile)
			}
		}
	}
	return n.lookupGlobalSymbol(name, ownerFile, filter)
}

func (n *navContext) lookupTemplate(
	tmplName string,
	ownerFile *workspaceFile,
) (*Symbol, *workspaceFile) {
	return n.lookupGlobalSymbol(tmplName, ownerFile, func(s *Symbol) bool {
		return s != nil && s.Kind == SymbolKindTemplate
	})
}

func (n *navContext) locationsForTemplateNames(
	names []string,
	ownerFile *workspaceFile,
	preserveOrder bool,
) protocol.LocationSlice {
	if len(names) == 0 {
		return nil
	}
	var locs []protocol.Location
	for _, name := range names {
		if tSym, _ := n.lookupTemplate(name, ownerFile); tSym != nil &&
			tSym.HasSourceLocation() {
			locs = append(locs, tSym.Location())
		}
	}
	if preserveOrder {
		return dedupLocationsPreserveOrder(locs)
	}
	return dedupAndSortLocations(locs)
}

func (n *navContext) resolveDeviceSymbol(
	ownerFile *workspaceFile,
) (*Symbol, *workspaceFile) {
	if ownerFile == nil || ownerFile.Symbols == nil {
		return nil, nil
	}
	if ownerFile.Symbols.DeviceSymbol != nil {
		return ownerFile.Symbols.DeviceSymbol, ownerFile
	}
	for _, sib := range n.siblingFilesOf(ownerFile) {
		if sib.Symbols != nil && sib.Symbols.DeviceSymbol != nil {
			return sib.Symbols.DeviceSymbol, sib
		}
	}
	return ownerFile.Symbols.DeviceOrGlobalSymbol(), ownerFile
}

func (n *navContext) resolveBaseIdent(
	base string,
	innermostScope *Scope,
	ownerFile *workspaceFile,
) (*Symbol, *workspaceFile) {
	if ownerFile == nil || ownerFile.Symbols == nil {
		return nil, nil
	}
	fileSyms := ownerFile.Symbols
	inh := n.inheritance()

	switch base {
	case "this":
		for sc := innermostScope; sc != nil; sc = sc.Parent {
			if sc.Owner != nil && sc.Kind == ScopeObject {
				return sc.Owner, ownerFile
			}
		}
		return n.resolveDeviceSymbol(ownerFile)
	case "parent":
		for sc := innermostScope; sc != nil; sc = sc.Parent {
			if sc.Owner != nil && sc.Kind == ScopeObject {
				return n.resolveParentOfObject(sc.Owner, ownerFile)
			}
		}
		return nil, nil
	case "dev":
		return n.resolveDeviceSymbol(ownerFile)
	}

	for sc := innermostScope; sc != nil; sc = sc.Parent {
		if s, ok := sc.Symbols[base]; ok {
			return s, n.fileForSymbol(s, ownerFile)
		}
		if sc.Kind == ScopeObject && sc.Owner != nil {
			if sym, foundFile := inh.lookupMemberInSymbol(
				sc.Owner,
				base,
				ownerFile,
			); sym != nil {
				return sym, foundFile
			}
		}
		if sc.Kind == ScopeGlobal {
			if len(fileSyms.DeviceTemplates) > 0 ||
				fileSyms.DeviceSymbol != nil {
				if sym, foundFile := inh.lookupMemberInSymbol(
					fileSyms.DeviceOrGlobalSymbol(),
					base,
					ownerFile,
				); sym != nil {
					return sym, foundFile
				}
			}
		}
	}

	return n.lookupGlobalSymbol(base, ownerFile, nil)
}

func (n *navContext) resolveParentOfObject(
	obj *Symbol,
	ownerFile *workspaceFile,
) (*Symbol, *workspaceFile) {
	if obj == nil {
		return nil, nil
	}
	if obj.Parent != nil {
		return obj.Parent, n.fileForSymbol(obj.Parent, ownerFile)
	}
	if obj.Kind == SymbolKindObject && !obj.IsDevice && !obj.IsInEach {
		return n.resolveDeviceSymbol(ownerFile)
	}
	if sym, foundFile := n.inheritance().lookupMemberInSymbol(
		obj,
		"parent",
		ownerFile,
	); sym != nil {
		return sym, foundFile
	}
	return nil, nil
}

func (n *navContext) resolveTargetSymbol(
	wf *workspaceFile,
	target *cursorTarget,
) (*Symbol, *workspaceFile) {
	if target == nil {
		return nil, nil
	}
	visited := make(map[symbolKey]struct{})
	expr := n.expr()
	switch target.kind {
	case targetDecl:
		return target.declSym, wf
	case targetTemplateRef:
		return n.lookupTemplate(target.name, wf)
	case targetTypeRef:
		if target.isStructTag {
			return expr.lookupStructTag(target.name, target.scope, wf)
		}
		return expr.lookupTypeOrTemplateByName(target.name, target.scope, wf)
	case targetDesignatedField:
		val := expr.resolveDesignatedField(
			target.designatedCur,
			target.designatedInit,
			target.scope,
			wf,
		)
		return val.Symbol, val.OwnerFile
	case targetExpr:
		val := expr.resolveExpr(target.expr, target.scope, wf, visited)
		return val.Symbol, val.OwnerFile
	case targetFallbackChain:
		return expr.resolveChainStrings(target.fallbackChain, target.scope, wf)
	}
	return nil, nil
}

func dedupLocationsPreserveOrder(
	locs []protocol.Location,
) protocol.LocationSlice {
	if len(locs) == 0 {
		return nil
	}
	seen := make(map[symbolKey]struct{}, len(locs))
	out := make([]protocol.Location, 0, len(locs))
	for _, loc := range locs {
		if loc.URI == "" {
			continue
		}
		key := symbolKey{URI: loc.URI, Range: loc.Range}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, loc)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func dedupAndSortLocations(locs []protocol.Location) protocol.LocationSlice {
	out := dedupLocationsPreserveOrder(locs)
	if len(out) <= 1 {
		return out
	}
	slices.SortFunc(out, func(a, b protocol.Location) int {
		return cmp.Or(
			cmp.Compare(a.URI, b.URI),
			cmp.Compare(a.Range.Start.Line, b.Range.Start.Line),
			cmp.Compare(a.Range.Start.Character, b.Range.Start.Character),
			cmp.Compare(a.Range.End.Line, b.Range.End.Line),
			cmp.Compare(a.Range.End.Character, b.Range.End.Character),
		)
	})
	return out
}
