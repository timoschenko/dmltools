// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import "github.com/timoschenko/dmltools/pkg/dmlast"

type inheritedWalkMode uint8

const (
	walkOnce inheritedWalkMode = iota
	walkMaxDepth
)

type inheritanceResolver struct {
	nav *navContext
}

// effectiveTemplatesForSymbol returns the set of all template names (and
// built-in object kind name) implemented by sym, including templates added
// transitively via base templates and matching `in each` blocks.
func (r inheritanceResolver) effectiveTemplatesForSymbol(
	sym *Symbol,
	ownerFile *workspaceFile,
) (map[string]struct{}, []*InEachBlock) {
	res, _ := r.effectiveTemplatesForSymbolRec(
		sym,
		ownerFile,
		make(map[symbolKey]struct{}),
	)
	return res.tmplSet, res.blocks
}

func (r inheritanceResolver) effectiveTemplatesForSymbolRec(
	sym *Symbol,
	ownerFile *workspaceFile,
	visiting map[symbolKey]struct{},
) (effectiveTmplResult, bool) {
	if sym == nil {
		return effectiveTmplResult{}, false
	}
	symKey := makeSymbolKey(sym)
	if symKey != (symbolKey{}) {
		if cached, ok := r.nav.effectiveTmplCache[symKey]; ok {
			return cached, false
		}
		if _, active := visiting[symKey]; active {
			return effectiveTmplResult{}, true
		}
		visiting[symKey] = struct{}{}
		defer delete(visiting, symKey)
	}

	tmplSet := make(map[string]struct{})
	var orderedTmpls []string
	var queue []string
	addTmpl := func(name string) {
		if name == "" {
			return
		}
		if _, seen := tmplSet[name]; !seen {
			tmplSet[name] = struct{}{}
			orderedTmpls = append(orderedTmpls, name)
			queue = append(queue, name)
		}
	}

	if sym.Kind == SymbolKindTemplate && sym.Name != "" {
		addTmpl(sym.Name)
	}
	if implTmpl := implicitObjectTemplateName(sym); implTmpl != "" {
		addTmpl(implTmpl)
	}
	for _, t := range sym.Templates {
		addTmpl(t)
	}
	if sym.IsDevice && ownerFile != nil {
		for _, f := range r.nav.unitFilesFor(ownerFile) {
			if f == nil || f.Symbols == nil {
				continue
			}
			for _, t := range f.Symbols.DeviceTemplates {
				addTmpl(t)
			}
		}
	}

	var candidateBlocks []*InEachBlock
	cycleHit := false
	if sym.Kind == SymbolKindObject && !sym.IsDevice && !sym.IsInEach {
		seenPtr := make(map[*InEachBlock]struct{})
		addBlock := func(b *InEachBlock) {
			if b == nil {
				return
			}
			if _, ok := seenPtr[b]; !ok {
				seenPtr[b] = struct{}{}
				candidateBlocks = append(candidateBlocks, b)
			}
		}

		for sc := sym.DefScope; sc != nil; sc = sc.Parent {
			for _, b := range sc.InEachBlocks {
				addBlock(b)
			}
			if sc.Kind == ScopeObject && sc.Owner != nil && sc.Owner != sym {
				ancFile := r.nav.fileForSymbol(sc.Owner, ownerFile)
				ancRes, ancCycle := r.effectiveTemplatesForSymbolRec(
					sc.Owner,
					ancFile,
					visiting,
				)
				if ancCycle {
					cycleHit = true
				}
				for _, tName := range ancRes.orderedTmpls {
					tSym, _ := r.nav.lookupTemplate(tName, ancFile)
					if tSym != nil && tSym.Scope != nil {
						for _, b := range tSym.Scope.InEachBlocks {
							addBlock(b)
						}
					}
				}
				for _, ancBlk := range ancRes.blocks {
					if ancBlk != nil && ancBlk.Symbol != nil &&
						ancBlk.Symbol.Scope != nil {
						for _, b := range ancBlk.Symbol.Scope.InEachBlocks {
							addBlock(b)
						}
					}
				}
			}
		}

		for _, b := range r.fileGlobalInEachBlocks(ownerFile) {
			addBlock(b)
		}
	}

	matchedBlocks := make(map[*InEachBlock]struct{})
	var orderedBlocks []*InEachBlock

	for {
		for len(queue) > 0 {
			curr := queue[0]
			queue = queue[1:]
			tSym, _ := r.nav.lookupTemplate(curr, ownerFile)
			if tSym == nil {
				continue
			}
			for _, base := range tSym.Templates {
				addTmpl(base)
			}
		}

		addedFromInEach := false
		for _, b := range candidateBlocks {
			if _, done := matchedBlocks[b]; done {
				continue
			}
			if !inEachMatchesSet(b, tmplSet) {
				continue
			}
			matchedBlocks[b] = struct{}{}
			orderedBlocks = append(orderedBlocks, b)
			if b.Symbol != nil {
				for _, t := range b.Symbol.Templates {
					if _, seen := tmplSet[t]; !seen {
						addTmpl(t)
						addedFromInEach = true
					}
				}
			}
		}
		if !addedFromInEach {
			break
		}
	}

	res := effectiveTmplResult{
		tmplSet:      tmplSet,
		orderedTmpls: orderedTmpls,
		blocks:       orderedBlocks,
	}
	if symKey != (symbolKey{}) && !cycleHit && r.nav.effectiveTmplCache != nil {
		r.nav.effectiveTmplCache[symKey] = res
	}
	return res, cycleHit
}

func (r inheritanceResolver) fileGlobalInEachBlocks(
	ownerFile *workspaceFile,
) []*InEachBlock {
	if ownerFile == nil {
		return nil
	}
	if cached, ok := r.nav.fileInEachCache[ownerFile.CanonPath]; ok {
		return cached
	}
	type tmplQueueItem struct {
		name string
		file *workspaceFile
	}
	var out []*InEachBlock
	seenPtr := make(map[*InEachBlock]struct{})
	addBlock := func(b *InEachBlock) {
		if b == nil {
			return
		}
		if _, ok := seenPtr[b]; !ok {
			seenPtr[b] = struct{}{}
			out = append(out, b)
		}
	}
	seenDevTmpls := make(map[string]struct{})
	var devQ []tmplQueueItem
	enqueueDevTmpl := func(name string, f *workspaceFile) {
		if name == "" {
			return
		}
		if _, seen := seenDevTmpls[name]; seen {
			return
		}
		seenDevTmpls[name] = struct{}{}
		devQ = append(devQ, tmplQueueItem{name: name, file: f})
	}

	enqueueDevTmpl("device", ownerFile)
	for _, f := range r.nav.unitFilesFor(ownerFile) {
		if f == nil || f.Symbols == nil {
			continue
		}
		if f.Symbols.GlobalScope != nil {
			for _, b := range f.Symbols.GlobalScope.InEachBlocks {
				addBlock(b)
			}
		}
		for _, tName := range f.Symbols.DeviceTemplates {
			enqueueDevTmpl(tName, f)
		}
	}
	for len(devQ) > 0 {
		item := devQ[0]
		devQ = devQ[1:]
		tSym, tFile := r.nav.lookupTemplate(item.name, item.file)
		if tSym == nil {
			continue
		}
		if tSym.Scope != nil {
			for _, b := range tSym.Scope.InEachBlocks {
				addBlock(b)
			}
		}
		for _, base := range tSym.Templates {
			enqueueDevTmpl(base, tFile)
		}
	}
	r.nav.fileInEachCache[ownerFile.CanonPath] = out
	return out
}

func (r inheritanceResolver) walkInheritedContainers(
	owner *Symbol,
	ownerFile *workspaceFile,
	mode inheritedWalkMode,
	visit func(container *Symbol, file *workspaceFile, depth int) bool,
) {
	if owner == nil {
		return
	}
	bestDepth := make(map[string]int)
	active := make(map[string]bool)

	var walkTemplates func(tmpls []string, f *workspaceFile, depth int) bool
	walkTemplates = func(tmpls []string, f *workspaceFile, depth int) bool {
		if depth > 64 {
			return true
		}
		for _, tmplName := range tmpls {
			if tmplName == "" || active[tmplName] {
				continue
			}
			if prev, seen := bestDepth[tmplName]; seen {
				if mode == walkOnce || depth <= prev {
					continue
				}
			}
			bestDepth[tmplName] = depth

			tSym, tFile := r.nav.lookupTemplate(tmplName, f)
			if tSym == nil {
				continue
			}
			if !visit(tSym, tFile, depth) {
				return false
			}
			active[tmplName] = true
			ok := walkTemplates(tSym.Templates, tFile, depth+1)
			delete(active, tmplName)
			if !ok {
				return false
			}
		}
		return true
	}

	if !walkTemplates(owner.Templates, ownerFile, 1) {
		return
	}
	if owner.IsDevice && ownerFile != nil {
		for _, f := range r.nav.unitFilesFor(ownerFile) {
			if f == nil || f.Symbols == nil ||
				len(f.Symbols.DeviceTemplates) == 0 {
				continue
			}
			if !walkTemplates(f.Symbols.DeviceTemplates, f, 1) {
				return
			}
		}
	}
	if owner.Kind == SymbolKindObject && !owner.IsInEach {
		_, blocks := r.effectiveTemplatesForSymbol(owner, ownerFile)
		for _, blk := range blocks {
			if blk.Symbol == nil {
				continue
			}
			blkFile := r.nav.fileForSymbol(blk.Symbol, ownerFile)
			if !visit(blk.Symbol, blkFile, 1) {
				return
			}
			if !walkTemplates(blk.Symbol.Templates, blkFile, 2) {
				return
			}
		}
		if implTmpl := implicitObjectTemplateName(owner); implTmpl != "" {
			walkTemplates([]string{implTmpl}, ownerFile, 1)
		}
	}
}

func implicitObjectTemplateName(sym *Symbol) string {
	if sym == nil || sym.Kind != SymbolKindObject || sym.IsInEach {
		return ""
	}
	if sym.IsDevice {
		return "device"
	}
	if sym.ObjectKind != dmlast.ObjectUnknown {
		return sym.ObjectKind.String()
	}
	return ""
}

func (r inheritanceResolver) lookupDirectMemberInContainer(
	sym *Symbol,
	memberName string,
	ownerFile *workspaceFile,
) (*Symbol, *workspaceFile) {
	if sym == nil || memberName == "" {
		return nil, nil
	}
	if child, ok := sym.Children[memberName]; ok {
		return child, r.nav.fileForSymbol(child, ownerFile)
	}
	if sym.Scope != nil {
		if child, ok := sym.Scope.Symbols[memberName]; ok {
			return child, r.nav.fileForSymbol(child, ownerFile)
		}
	}
	return nil, nil
}

func (r inheritanceResolver) lookupMemberInSymbol(
	sym *Symbol,
	memberName string,
	ownerFile *workspaceFile,
) (*Symbol, *workspaceFile) {
	if sym == nil || memberName == "" {
		return nil, nil
	}
	if found, foundFile := r.lookupDirectMemberInContainer(
		sym,
		memberName,
		ownerFile,
	); found != nil {
		return found, foundFile
	}

	var found *Symbol
	var foundFile *workspaceFile
	r.walkInheritedContainers(
		sym,
		ownerFile,
		walkOnce,
		func(container *Symbol, file *workspaceFile, _ int) bool {
			if f, ff := r.lookupDirectMemberInContainer(
				container,
				memberName,
				file,
			); f != nil {
				found = f
				foundFile = ff
				return false
			}
			return true
		},
	)
	if found != nil {
		return found, foundFile
	}

	if sym.EachTemplate != "" {
		if tSym, tFile := r.nav.lookupTemplate(
			sym.EachTemplate,
			ownerFile,
		); tSym != nil {
			if found, foundFile := r.lookupMemberInSymbol(
				tSym,
				memberName,
				tFile,
			); found != nil {
				return found, foundFile
			}
		}
	}

	if ownerFile != nil && ownerFile.Symbols != nil &&
		(sym == ownerFile.Symbols.DeviceSymbol || sym.IsDevice) {
		searchUnitFiles := func(files []*workspaceFile) (*Symbol, *workspaceFile) {
			for _, f := range files {
				if f == nil || f.Symbols == nil ||
					f.Symbols.GlobalScope == nil {
					continue
				}
				if s, ok := f.Symbols.GlobalScope.Symbols[memberName]; ok &&
					s != nil && !s.IsDevice && isDeviceMemberKind(s.Kind) {
					return s, f
				}
			}
			return nil, nil
		}
		if s, f := searchUnitFiles(r.nav.directImportsOf(ownerFile)); s != nil {
			return s, f
		}
		if s, f := searchUnitFiles(r.nav.siblingFilesOf(ownerFile)); s != nil {
			return s, f
		}
	}
	return nil, nil
}

func containerMemberDecls(
	container *Symbol,
	name string,
	kind SymbolKind,
) []*Symbol {
	if container == nil || name == "" {
		return nil
	}
	if container.Scope != nil && len(container.Scope.Decls[name]) > 0 {
		var out []*Symbol
		for _, cand := range container.Scope.Decls[name] {
			if cand != nil && cand.Kind == kind {
				out = append(out, cand)
			}
		}
		return out
	}
	if mem, ok := container.Children[name]; ok && mem != nil &&
		mem.Kind == kind {
		return []*Symbol{mem}
	}
	return nil
}

func (r inheritanceResolver) resolveDefaultTarget(
	scope *Scope,
	ownerFile *workspaceFile,
) (*Symbol, *workspaceFile) {
	var methodSym, objSym *Symbol
	for sc := scope; sc != nil; sc = sc.Parent {
		if methodSym == nil && sc.Kind == ScopeMethod && sc.Owner != nil {
			methodSym = sc.Owner
		}
		if objSym == nil && sc.Kind == ScopeObject && sc.Owner != nil {
			objSym = sc.Owner
		}
		if methodSym != nil && objSym != nil {
			break
		}
	}
	if methodSym == nil || methodSym.Name == "" {
		return nil, nil
	}
	if objSym == nil && ownerFile != nil && ownerFile.Symbols != nil {
		objSym = ownerFile.Symbols.DeviceOrGlobalSymbol()
	}

	methodKey := makeSymbolKey(methodSym)
	type defaultCand struct {
		sym  *Symbol
		file *workspaceFile
	}
	var cands []defaultCand
	seenCands := make(map[symbolKey]struct{})
	addCand := func(sym *Symbol, file *workspaceFile) {
		if sym == nil {
			return
		}
		key := makeSymbolKey(sym)
		if key == methodKey {
			return
		}
		if _, ok := seenCands[key]; ok {
			return
		}
		seenCands[key] = struct{}{}
		cands = append(cands, defaultCand{sym: sym, file: file})
	}

	r.walkInheritedContainers(
		objSym,
		ownerFile,
		walkOnce,
		func(container *Symbol, file *workspaceFile, _ int) bool {
			for _, cand := range containerMemberDecls(
				container,
				methodSym.Name,
				SymbolKindMethod,
			) {
				addCand(cand, r.nav.fileForSymbol(cand, file))
			}
			return true
		},
	)

	for _, c := range cands {
		if c.sym.IsDefinition && c.sym.IsDefault {
			return c.sym, c.file
		}
	}
	for _, c := range cands {
		if c.sym.IsDefinition {
			return c.sym, c.file
		}
	}
	if len(cands) > 0 {
		return cands[0].sym, cands[0].file
	}
	return nil, nil
}
