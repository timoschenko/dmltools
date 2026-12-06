// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"
	"path/filepath"
	"slices"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/fs/lookup"
	"go.lsp.dev/uri"
)

type workspaceIndex struct {
	files          map[string]*workspaceFile
	orderedPaths   []string
	forwardImports map[string][]string
	reverseImports map[string][]string
}

const implicitBuiltinsImport = "dml-builtins.dml"

func resolveImportPath(
	fsCache *FsCache,
	currentURIStr string,
	workspaceRoot string,
	cfg *Config,
	importRelPath string,
) (uri.URI, bool) {
	currentPath, err := CanonicalPath(currentURIStr)
	var searchDirs []string
	seenDirs := make(map[string]struct{})
	addDir := func(dir string) {
		if dir == "" {
			return
		}
		if _, ok := seenDirs[dir]; ok {
			return
		}
		seenDirs[dir] = struct{}{}
		searchDirs = append(searchDirs, dir)
	}

	var wsPath string
	if workspaceRoot != "" {
		if p, wsErr := CanonicalPath(workspaceRoot); wsErr == nil {
			wsPath = p
		}
	}
	if err == nil && currentPath != "" {
		addDir(filepath.Dir(currentPath))
	} else if wsPath != "" {
		currentPath = filepath.Join(wsPath, "root.dml")
	}
	if currentPath != "" {
		for _, incDir := range cfg.IncludesForFile(
			currentPath,
			workspaceRoot,
		) {
			addDir(incDir)
		}
	}
	addDir(wsPath)

	if currentPath == "" || len(searchDirs) == 0 {
		return "", false
	}

	lookupCache := fsCache.LookupCache()
	resolved, ok := dmlast.ResolveImportPath(
		currentPath,
		importRelPath,
		searchDirs,
		func(candidate string) bool {
			meta, statErr := lookupCache.Stat(candidate)
			return statErr == nil && meta.Mode.IsRegular()
		},
	)
	if !ok {
		return "", false
	}

	return uri.File(resolved), true
}

func resolveImplicitBuiltinsPath(
	fsCache *FsCache,
	wf *workspaceFile,
	workspaceRoot string,
	cfg *Config,
) (string, bool) {
	if wf == nil || (wf.AST != nil && wf.AST.IsDML12()) {
		return "", false
	}
	targetURI, ok := resolveImportPath(
		fsCache,
		string(wf.URI),
		workspaceRoot,
		cfg,
		implicitBuiltinsImport,
	)
	if !ok {
		return "", false
	}
	impCanon, err := CanonicalPath(string(targetURI))
	if err != nil || impCanon == wf.CanonPath {
		return "", false
	}
	return impCanon, true
}

func resolveFileImports(
	fsCache *FsCache,
	wf *workspaceFile,
	workspaceRoot string,
	cfg *Config,
) []string {
	if wf == nil || wf.Symbols == nil {
		return nil
	}
	seen := make(map[string]struct{}, len(wf.Symbols.Imports)+1)
	out := make([]string, 0, len(wf.Symbols.Imports)+1)
	addImp := func(canon string) {
		if canon == "" || canon == wf.CanonPath {
			return
		}
		if _, ok := seen[canon]; ok {
			return
		}
		seen[canon] = struct{}{}
		out = append(out, canon)
	}
	for _, imp := range wf.Symbols.Imports {
		targetURI, ok := resolveImportPath(
			fsCache,
			string(wf.URI),
			workspaceRoot,
			cfg,
			imp.Path,
		)
		if !ok {
			continue
		}
		if impCanon, err := CanonicalPath(string(targetURI)); err == nil {
			addImp(impCanon)
		}
	}
	if builtinsCanon, ok := resolveImplicitBuiltinsPath(
		fsCache,
		wf,
		workspaceRoot,
		cfg,
	); ok {
		addImp(builtinsCanon)
	}
	return out
}

func buildWorkspaceIndex(
	ctx context.Context,
	fsCache *FsCache,
	workspaceRoot string,
	seedURI string,
	cfg *Config,
) (*workspaceIndex, error) {
	ws := &workspaceIndex{
		files:          make(map[string]*workspaceFile),
		forwardImports: make(map[string][]string),
		reverseImports: make(map[string][]string),
	}

	queued := make(map[string]struct{})
	var queue []string
	enqueue := func(pathOrURI string) {
		if pathOrURI == "" {
			return
		}
		canon, err := CanonicalPath(pathOrURI)
		if err != nil {
			return
		}
		if _, seen := queued[canon]; seen {
			return
		}
		queued[canon] = struct{}{}
		queue = append(queue, canon)
	}

	enqueue(seedURI)
	for _, openPath := range fsCache.OpenPaths() {
		enqueue(openPath)
	}

	if workspaceRoot != "" {
		if wsPath, err := CanonicalPath(workspaceRoot); err == nil {
			if meta, statErr := fsCache.Stat(wsPath); statErr == nil &&
				meta.Mode.IsDir() {
				finder, fErr := lookup.NewFinder(
					lookup.WithCache(fsCache.LookupCache()),
					lookup.WithInclude(`\.dml$`),
					lookup.WithIgnoreFiles(lookup.FileGitIgnore),
				)
				if fErr == nil {
					if collected, cErr := finder.Collect(
						[]string{wsPath},
					); cErr == nil {
						for _, p := range collected {
							enqueue(p)
						}
					}
				}
			}
		}
	}

	fwdSeen := make(map[string]map[string]struct{})
	revSeen := make(map[string]map[string]struct{})
	addEdge := func(from, to string) {
		if fwdSeen[from] == nil {
			fwdSeen[from] = make(map[string]struct{})
		}
		if _, ok := fwdSeen[from][to]; !ok {
			fwdSeen[from][to] = struct{}{}
			ws.forwardImports[from] = append(ws.forwardImports[from], to)
		}
		if revSeen[to] == nil {
			revSeen[to] = make(map[string]struct{})
		}
		if _, ok := revSeen[to][from]; !ok {
			revSeen[to][from] = struct{}{}
			ws.reverseImports[to] = append(ws.reverseImports[to], from)
		}
	}

	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		currPath := queue[0]
		queue = queue[1:]

		wf, err := loadWorkspaceFile(ctx, fsCache, currPath)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			continue
		}
		if wf.AST != nil && wf.AST.IsDML12() {
			continue
		}
		ws.files[currPath] = wf

		if wf.Symbols == nil {
			continue
		}
		for _, impCanon := range resolveFileImports(
			fsCache,
			wf,
			workspaceRoot,
			cfg,
		) {
			addEdge(currPath, impCanon)
			enqueue(impCanon)
		}
	}

	ws.orderedPaths = make([]string, 0, len(ws.files))
	for p := range ws.files {
		ws.orderedPaths = append(ws.orderedPaths, p)
	}
	slices.Sort(ws.orderedPaths)

	return ws, nil
}

func (ws *workspaceIndex) collectDirectImports(
	startCanon string,
	visited map[string]struct{},
) []*workspaceFile {
	if ws == nil {
		return nil
	}
	visited[startCanon] = struct{}{}
	queue := []string{startCanon}
	var out []*workspaceFile

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, nxt := range ws.forwardImports[curr] {
			if _, seen := visited[nxt]; seen {
				continue
			}
			visited[nxt] = struct{}{}
			if wf := ws.files[nxt]; wf != nil {
				out = append(out, wf)
			}
			queue = append(queue, nxt)
		}
	}
	return out
}

// directImportClosure returns the files imported directly or transitively by
// startCanon (excluding startCanon itself) in BFS order.
func (ws *workspaceIndex) directImportClosure(
	startCanon string,
) []*workspaceFile {
	if ws == nil {
		return nil
	}
	return ws.collectDirectImports(startCanon, make(map[string]struct{}))
}

func (ws *workspaceIndex) collectUnitSiblings(
	startCanon string,
	seen map[string]struct{},
) []*workspaceFile {
	if ws == nil {
		return nil
	}
	startWF := ws.files[startCanon]
	if startWF != nil && startWF.Symbols != nil &&
		startWF.Symbols.DeviceSymbol != nil {
		return nil
	}

	visitedRev := map[string]struct{}{startCanon: {}}
	revQueue := []string{startCanon}
	var roots []string

	for len(revQueue) > 0 {
		curr := revQueue[0]
		revQueue = revQueue[1:]
		parents := ws.reverseImports[curr]
		if len(parents) == 0 && curr != startCanon {
			roots = append(roots, curr)
			continue
		}
		for _, parent := range parents {
			if _, ok := visitedRev[parent]; ok {
				continue
			}
			visitedRev[parent] = struct{}{}
			pwf := ws.files[parent]
			if pwf != nil && pwf.Symbols != nil &&
				pwf.Symbols.DeviceSymbol != nil {
				roots = append(roots, parent)
				continue
			}
			revQueue = append(revQueue, parent)
		}
	}

	if len(roots) == 0 {
		return nil
	}

	var out []*workspaceFile
	for _, root := range roots {
		rootQueue := []string{root}
		if _, ok := seen[root]; !ok {
			seen[root] = struct{}{}
			if wf := ws.files[root]; wf != nil {
				out = append(out, wf)
			}
		}
		for len(rootQueue) > 0 {
			curr := rootQueue[0]
			rootQueue = rootQueue[1:]
			for _, nxt := range ws.forwardImports[curr] {
				if _, ok := seen[nxt]; ok {
					continue
				}
				seen[nxt] = struct{}{}
				if wf := ws.files[nxt]; wf != nil {
					out = append(out, wf)
				}
				rootQueue = append(rootQueue, nxt)
			}
		}
	}
	return out
}

// compilationUnitSiblings returns files that share an enclosing compilation
// unit (device root or top-most importer) with startCanon, excluding
// startCanon itself and files already in startCanon's direct import closure.
func (ws *workspaceIndex) compilationUnitSiblings(
	startCanon string,
) []*workspaceFile {
	if ws == nil {
		return nil
	}
	seen := make(map[string]struct{})
	ws.collectDirectImports(startCanon, seen)
	return ws.collectUnitSiblings(startCanon, seen)
}

// reverseImportCone returns the set of canonical file paths in targetCanon's
// compilation unit(s): targetCanon itself, files that directly or transitively
// import it, sibling files sharing an enclosing compilation unit, and files
// directly or transitively imported by targetCanon.
func (ws *workspaceIndex) reverseImportCone(
	targetCanon string,
) map[string]struct{} {
	cone := map[string]struct{}{targetCanon: {}}
	if ws == nil {
		return cone
	}
	queue := []string{targetCanon}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, imp := range ws.reverseImports[curr] {
			if _, seen := cone[imp]; !seen {
				cone[imp] = struct{}{}
				queue = append(queue, imp)
			}
		}
	}
	ws.collectDirectImports(targetCanon, cone)
	ws.collectUnitSiblings(targetCanon, cone)
	return cone
}

func (ws *workspaceIndex) allFiles() []*workspaceFile {
	if ws == nil {
		return nil
	}
	out := make([]*workspaceFile, 0, len(ws.orderedPaths))
	for _, p := range ws.orderedPaths {
		if wf := ws.files[p]; wf != nil && wf.Symbols != nil {
			out = append(out, wf)
		}
	}
	return out
}

func (ws *workspaceIndex) filesInConeOrAll(
	wf *workspaceFile,
) []*workspaceFile {
	if ws == nil {
		return nil
	}
	if wf != nil {
		return ws.filesInCone(wf.CanonPath)
	}
	return ws.allFiles()
}

func (ws *workspaceIndex) filesInSetOrAll(
	cone map[string]struct{},
) []*workspaceFile {
	if ws == nil {
		return nil
	}
	if cone != nil {
		return ws.filesInSet(cone)
	}
	return ws.allFiles()
}

func (ws *workspaceIndex) filesInCone(canonPath string) []*workspaceFile {
	if ws == nil {
		return nil
	}
	return ws.filesInSet(ws.reverseImportCone(canonPath))
}

func (ws *workspaceIndex) filesInSet(
	cone map[string]struct{},
) []*workspaceFile {
	if ws == nil || len(cone) == 0 {
		return nil
	}
	out := make([]*workspaceFile, 0, len(cone))
	for _, p := range ws.orderedPaths {
		if _, ok := cone[p]; !ok {
			continue
		}
		if wf := ws.files[p]; wf != nil && wf.Symbols != nil {
			out = append(out, wf)
		}
	}
	return out
}
