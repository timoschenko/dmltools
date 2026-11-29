// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lookup

import (
	"fmt"
	iofs "io/fs"
	"path/filepath"
	"slices"
)

type collectContext struct {
	projectRoot      string
	evalProjectRoot  string
	boundaryRoot     string
	evalBoundaryRoot string
	startMeta        FileMeta
	seen             map[string]bool
	files            *[]string
}

type ignoreStackInfo struct {
	stack            []IgnoreRuleSet
	boundaryRoot     string
	evalBoundaryRoot string
	startMeta        FileMeta
	startDir         string
	absStart         string
	isFile           bool
}

func (f *fileFinder) ignoreEnabled() bool {
	return f.ignoreMatcher != nil && len(f.ignoreFiles) > 0
}

func (f *fileFinder) resolveSourceProjectRoot(
	src string,
	isDir bool,
	sharedRoot string,
	sharedEvalRoot string,
) (string, string) {
	if sharedRoot != "" {
		return sharedRoot, sharedEvalRoot
	}
	root, err := f.ResolveProjectRoot([]string{src})
	if err == nil && root != "" {
		return root, f.cache.EvalBoundaryRoot(root)
	}
	absSrc := filepath.Clean(src)
	if abs, absErr := f.cache.Abs(src); absErr == nil {
		absSrc = filepath.Clean(abs)
	}
	fallback := absSrc
	if !isDir {
		fallback = filepath.Dir(absSrc)
	}
	return fallback, f.cache.EvalBoundaryRoot(fallback)
}

func (f *fileFinder) Collect(sources []string) ([]string, error) {
	seen := make(map[string]bool)
	var files []string

	sharedRoot, _ := f.ResolveProjectRoot(sources)
	sharedEvalRoot := ""
	if sharedRoot != "" {
		sharedEvalRoot = f.cache.EvalBoundaryRoot(sharedRoot)
	}

	for _, src := range sources {
		info, err := f.cache.Stat(src)
		if err != nil {
			return nil, fmt.Errorf("reading file %s: %w", src, err)
		}

		srcRoot, evalSrcRoot := f.resolveSourceProjectRoot(
			src,
			info.Mode.IsDir(),
			sharedRoot,
			sharedEvalRoot,
		)

		if info.Mode.IsDir() {
			cleanSrc := filepath.Clean(src)
			ctx := &collectContext{
				projectRoot:     srcRoot,
				evalProjectRoot: evalSrcRoot,
				seen:            seen,
				files:           &files,
			}
			var stack []IgnoreRuleSet
			absSrc := cleanSrc
			if abs, absErr := f.cache.Abs(src); absErr == nil {
				absSrc = filepath.Clean(abs)
			}

			if f.ignoreEnabled() {
				igInfo, initErr := f.initCollectIgnoreStack(src)
				if initErr != nil {
					return nil, initErr
				}
				stack = igInfo.stack
				ctx.boundaryRoot = igInfo.boundaryRoot
				ctx.evalBoundaryRoot = igInfo.evalBoundaryRoot
				ctx.startMeta = igInfo.startMeta
				absSrc = igInfo.startDir
			}

			if err := f.walkCollectDir(
				ctx,
				src,
				absSrc,
				stack,
				false,
			); err != nil {
				return nil, err
			}
		} else {
			rel := f.bestEffortRelPath(srcRoot, evalSrcRoot, src)
			if f.filter.IsForceExcluded(rel, false) {
				f.notifyIgnore(
					filepath.Clean(src),
					false,
					FilterForceExclude,
				)
				continue
			}
			cleanPath := filepath.Clean(src)
			if !seen[cleanPath] {
				seen[cleanPath] = true
				files = append(files, cleanPath)
			}
		}
	}

	slices.Sort(files)
	return files, nil
}

func (f *fileFinder) MatchIgnore(path string) (string, error) {
	if !f.ignoreEnabled() {
		return "", nil
	}
	info, err := f.initCollectIgnoreStack(path)
	if err != nil {
		return "", err
	}
	if len(info.stack) == 0 {
		return "", nil
	}
	return f.ignoreMatcher.Match(
		info.stack,
		info.absStart,
		!info.isFile,
	), nil
}

func (f *fileFinder) initCollectIgnoreStack(
	src string,
) (ignoreStackInfo, error) {
	startDir, absStart, isFile, startMeta, err := f.cache.ResolveStart(src)
	if err != nil {
		return ignoreStackInfo{}, err
	}

	dirs, boundary, resolvedMeta, err := f.cache.ResolveDirChain(
		startDir,
		startMeta,
	)
	if err != nil {
		return ignoreStackInfo{}, err
	}

	evalBoundaryRoot := f.cache.EvalBoundaryRoot(boundary.RootDir)
	var stack []IgnoreRuleSet
	for _, dir := range slices.Backward(dirs) {
		loaded, loadErr := f.loadDirIgnoreRules(
			dir,
			boundary.RootDir,
			evalBoundaryRoot,
			resolvedMeta,
		)
		if loadErr != nil {
			return ignoreStackInfo{}, loadErr
		}
		stack = append(stack, loaded...)
	}

	return ignoreStackInfo{
		stack:            stack,
		boundaryRoot:     boundary.RootDir,
		evalBoundaryRoot: evalBoundaryRoot,
		startMeta:        resolvedMeta,
		startDir:         startDir,
		absStart:         absStart,
		isFile:           isFile,
	}, nil
}

func (f *fileFinder) loadDirIgnoreRules(
	dir string,
	_ string,
	evalBoundaryRoot string,
	startMeta FileMeta,
) ([]IgnoreRuleSet, error) {
	found, skipErr := f.probeDirUnfiltered(
		dir,
		evalBoundaryRoot,
		startMeta,
		f.ignoreFiles,
	)
	if skipErr != nil {
		return nil, skipErr
	}
	if len(found) == 0 {
		return nil, nil
	}

	rules := make([]IgnoreRuleSet, 0, len(found))
	for _, df := range found {
		rs, loadErr := f.ignoreMatcher.LoadFile(df)
		if loadErr != nil {
			return nil, fmt.Errorf(
				"reading ignore file %s: %w",
				df.Path,
				loadErr,
			)
		}
		rules = append(rules, rs)
	}
	return rules, nil
}

func dirHasAnyCandidate(entries []iofs.DirEntry, names []string) bool {
	for _, de := range entries {
		if slices.Contains(names, de.Name()) {
			return true
		}
	}
	return false
}

func (f *fileFinder) walkCollectDir(
	ctx *collectContext,
	currDir string,
	absCurrDir string,
	stack []IgnoreRuleSet,
	probeSelf bool,
) error {
	entries, err := f.cache.DirEntries(currDir)
	if err != nil {
		return fmt.Errorf("reading file %s: %w", currDir, err)
	}

	activeStack := stack
	if probeSelf && f.ignoreEnabled() &&
		dirHasAnyCandidate(entries, f.ignoreFiles) {
		loaded, loadErr := f.loadDirIgnoreRules(
			absCurrDir,
			ctx.boundaryRoot,
			ctx.evalBoundaryRoot,
			ctx.startMeta,
		)
		if loadErr != nil {
			return loadErr
		}
		if len(loaded) > 0 {
			activeStack = append(slices.Clone(stack), loaded...)
		}
	}

	for _, d := range entries {
		path := filepath.Join(currDir, d.Name())
		absPath := filepath.Join(absCurrDir, d.Name())
		cleanPath := filepath.Clean(path)
		isDir := d.IsDir()
		rel := f.bestEffortRelPath(
			ctx.projectRoot,
			ctx.evalProjectRoot,
			absPath,
		)

		if f.ignoreMatcher != nil && len(activeStack) > 0 {
			if igName := f.ignoreMatcher.Match(
				activeStack,
				absPath,
				isDir,
			); igName != "" {
				f.notifyIgnore(cleanPath, isDir, igName)
				continue
			}
		}

		if flt := f.filter.MatchExclude(rel, isDir); flt != "" {
			f.notifyIgnore(cleanPath, isDir, flt)
			continue
		}

		if d.Type()&iofs.ModeSymlink != 0 {
			targetInfo, statErr := f.cache.Stat(path)
			if statErr != nil || targetInfo.Mode.IsDir() {
				continue
			}
			if ctx.evalProjectRoot != "" &&
				!f.cache.IsWithinBoundary(ctx.evalProjectRoot, absPath) {
				continue
			}
		}

		if isDir {
			if err := f.walkCollectDir(
				ctx,
				path,
				absPath,
				activeStack,
				true,
			); err != nil {
				return err
			}
			continue
		}

		if !f.filter.IsIncluded(rel) {
			f.notifyIgnore(cleanPath, false, FilterInclude)
			continue
		}

		if !ctx.seen[cleanPath] {
			ctx.seen[cleanPath] = true
			*ctx.files = append(*ctx.files, cleanPath)
		}
	}

	return nil
}
