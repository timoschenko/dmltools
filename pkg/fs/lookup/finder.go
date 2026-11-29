// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lookup

import (
	"fmt"
	iofs "io/fs"
	"path/filepath"
	"slices"
	"sync"

	"github.com/timoschenko/dmltools/pkg/fs"
)

// Finder combines [Cache] and [Filter] to perform upward configuration
// discovery and downward recursive source collection.
type Finder interface {
	// FindChain walks upward from startPath to the effective boundary and
	// returns all matching files ordered Root-to-Leaf (outermost first,
	// nearest to startPath last). Within the same directory, matches follow
	// the order of names (or lexical order when matching via Include regex).
	FindChain(startPath string, names ...string) ([]DiscoveredFile, error)

	// FindNearest walks upward from startPath to the effective boundary and
	// returns the closest matching file to startPath.
	FindNearest(
		startPath string,
		names ...string,
	) (DiscoveredFile, bool, error)

	// Collect discovers, filters, deduplicates, and lexically sorts file paths
	// from the provided source files and directories.
	Collect(sources []string) ([]string, error)

	// ResolveProjectRoot finds the project root for the provided sources by
	// locating their deepest common parent and walking upward to the active
	// VCS/boundary root (matching Black's find_project_root). Returns "" if
	// sources share no common parent (e.g., different Windows drives).
	ResolveProjectRoot(sources []string) (string, error)

	// IsForceExcludedPath reports whether path matches --force-exclude either
	// as a raw normalized path or relative to its resolved project root.
	IsForceExcludedPath(path string) bool

	// MatchIgnore evaluates configured ignore files (.gitignore, .ignore) for
	// path within its resolved boundary, returning the matching ignore file
	// name or an empty string if not ignored.
	MatchIgnore(path string) (string, error)

	// SetOnIgnore registers the callback invoked when Collect skips a path
	// due to inclusion or exclusion filters.
	SetOnIgnore(cb IgnoreCallback)

	// Cache returns the underlying [Cache] instance.
	Cache() Cache

	// Filter returns the underlying [Filter] instance.
	Filter() Filter
}

type fileFinder struct {
	cache         Cache
	filter        Filter
	ignoreMatcher IgnoreMatcher
	ignoreFiles   []string
	mu            sync.RWMutex
	onIgnore      IgnoreCallback
}

// NewFinder constructs a [Finder] using injected [WithCache], [WithFilter], or
// [WithIgnoreMatcher] instances, or creating defaults from the provided options.
func NewFinder(opts ...Option) (Finder, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	f := cfg.filter
	if f == nil {
		rf, err := newFilterFromConfig(&cfg.filterCfg)
		if err != nil {
			return nil, err
		}
		f = rf
	}

	c := cfg.cache
	if c == nil {
		c = newCacheFromConfig(&cfg.cacheCfg)
	}

	im := cfg.ignoreMatcher
	if im == nil && len(cfg.ignoreFiles) > 0 {
		im = newIgnoreMatcher(cfg.cacheCfg.fsys)
	}

	return &fileFinder{
		cache:         c,
		filter:        f,
		ignoreMatcher: im,
		ignoreFiles:   slices.Clone(cfg.ignoreFiles),
		onIgnore:      cfg.onIgnore,
	}, nil
}

func (f *fileFinder) Cache() Cache {
	return f.cache
}

func (f *fileFinder) Filter() Filter {
	return f.filter
}

func (f *fileFinder) SetOnIgnore(cb IgnoreCallback) {
	f.mu.Lock()
	f.onIgnore = cb
	f.mu.Unlock()
}

func (f *fileFinder) notifyIgnore(path string, isDir bool, filterName string) {
	f.mu.RLock()
	cb := f.onIgnore
	f.mu.RUnlock()
	if cb != nil {
		cb(path, isDir, filterName)
	}
}

func (f *fileFinder) FindChain(
	startPath string,
	names ...string,
) ([]DiscoveredFile, error) {
	startDir, absStart, isFile, startMeta, err := f.cache.ResolveStart(
		startPath,
	)
	if err != nil {
		return nil, err
	}

	dirs, boundary, resolvedMeta, err := f.cache.ResolveDirChain(
		startDir,
		startMeta,
	)
	if err != nil {
		return nil, err
	}

	if isFile {
		relStart := relPathForFilter(boundary.RootDir, absStart)
		if flt := f.filter.MatchExclude(relStart, false); flt != "" {
			_ = f.cache.HandleSkip(
				absStart,
				SkipExcluded,
				fmt.Errorf("matched %s", flt),
			)
			return nil, nil
		}
	}

	evalBoundaryRoot := f.cache.EvalBoundaryRoot(boundary.RootDir)
	var results []DiscoveredFile

	for _, dir := range slices.Backward(dirs) {
		found, skipErr := f.probeDir(
			dir,
			boundary.RootDir,
			evalBoundaryRoot,
			resolvedMeta,
			names,
			false,
		)
		if skipErr != nil {
			return nil, skipErr
		}
		results = append(results, found...)
	}

	return results, nil
}

func (f *fileFinder) FindNearest(
	startPath string,
	names ...string,
) (DiscoveredFile, bool, error) {
	startDir, absStart, isFile, startMeta, err := f.cache.ResolveStart(
		startPath,
	)
	if err != nil {
		return DiscoveredFile{}, false, err
	}

	dirs, boundary, resolvedMeta, err := f.cache.ResolveDirChain(
		startDir,
		startMeta,
	)
	if err != nil {
		return DiscoveredFile{}, false, err
	}

	if isFile {
		relStart := relPathForFilter(boundary.RootDir, absStart)
		if flt := f.filter.MatchExclude(relStart, false); flt != "" {
			_ = f.cache.HandleSkip(
				absStart,
				SkipExcluded,
				fmt.Errorf("matched %s", flt),
			)
			return DiscoveredFile{}, false, nil
		}
	}

	evalBoundaryRoot := f.cache.EvalBoundaryRoot(boundary.RootDir)

	for _, dir := range dirs {
		found, skipErr := f.probeDir(
			dir,
			boundary.RootDir,
			evalBoundaryRoot,
			resolvedMeta,
			names,
			true,
		)
		if skipErr != nil {
			return DiscoveredFile{}, false, skipErr
		}
		if len(found) > 0 {
			return found[0], true, nil
		}
	}

	return DiscoveredFile{}, false, nil
}

func (f *fileFinder) probeDir(
	dir string,
	boundaryRoot string,
	evalBoundaryRoot string,
	startMeta FileMeta,
	names []string,
	stopOnFirst bool,
) ([]DiscoveredFile, error) {
	relDir := relPathForFilter(boundaryRoot, dir)
	if flt := f.filter.MatchExclude(relDir, true); flt != "" {
		_ = f.cache.HandleSkip(
			dir,
			SkipExcluded,
			fmt.Errorf("matched %s", flt),
		)
		return nil, nil
	}

	candidates, err := f.candidatesForDir(dir, boundaryRoot, names)
	if err != nil {
		return nil, err
	}

	var results []DiscoveredFile
	for _, name := range candidates {
		if name == "" {
			continue
		}
		candidatePath := filepath.Join(dir, name)
		relFile := relPathForFilter(boundaryRoot, candidatePath)
		if flt := f.filter.MatchExclude(relFile, false); flt != "" {
			_ = f.cache.HandleSkip(
				candidatePath,
				SkipExcluded,
				fmt.Errorf("matched %s", flt),
			)
			continue
		}

		df, ok, skipErr := f.cache.ProbeCandidate(
			dir,
			name,
			candidatePath,
			evalBoundaryRoot,
			startMeta,
		)
		if skipErr != nil {
			return nil, skipErr
		}
		if ok {
			results = append(results, df)
			if stopOnFirst {
				return results, nil
			}
		}
	}
	return results, nil
}

func (f *fileFinder) probeDirUnfiltered(
	dir string,
	evalBoundaryRoot string,
	startMeta FileMeta,
	names []string,
) ([]DiscoveredFile, error) {
	candidates := uniqueNonEmpty(names)
	var results []DiscoveredFile
	for _, name := range candidates {
		candidatePath := filepath.Join(dir, name)
		df, ok, skipErr := f.cache.ProbeCandidate(
			dir,
			name,
			candidatePath,
			evalBoundaryRoot,
			startMeta,
		)
		if skipErr != nil {
			return nil, skipErr
		}
		if ok {
			results = append(results, df)
		}
	}
	return results, nil
}

func uniqueNonEmpty(names []string) []string {
	if len(names) == 0 {
		return nil
	}
	out := make([]string, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, n := range names {
		if n == "" {
			continue
		}
		if _, ok := seen[n]; ok {
			continue
		}
		seen[n] = struct{}{}
		out = append(out, n)
	}
	return out
}

func (f *fileFinder) candidatesForDir(
	dir string,
	boundaryRoot string,
	names []string,
) ([]string, error) {
	if len(names) > 0 {
		return uniqueNonEmpty(names), nil
	}
	if !f.filter.HasInclude() {
		return nil, nil
	}

	entries, err := f.cache.DirEntries(dir)
	if err != nil {
		return nil, f.cache.HandleSkip(dir, SkipPermissionDenied, err)
	}

	var matched []string
	for _, de := range entries {
		if de.IsDir() {
			continue
		}
		full := filepath.Join(dir, de.Name())
		rel := relPathForFilter(boundaryRoot, full)
		if f.filter.IsIncluded(rel) {
			matched = append(matched, de.Name())
		}
	}
	return matched, nil
}

func relPathForFilter(boundaryRoot, fullPath string) string {
	if rel, err := filepath.Rel(boundaryRoot, fullPath); err == nil {
		if rel == "." {
			return ""
		}
		return rel
	}
	return fullPath
}

func (f *fileFinder) ResolveProjectRoot(sources []string) (string, error) {
	if len(sources) == 0 {
		sources = []string{"."}
	}

	baseDirs := make([]string, 0, len(sources))
	for _, src := range sources {
		abs, err := f.cache.Abs(src)
		if err != nil {
			return "", err
		}
		resolved := f.resolveBestEffortEvalPath(filepath.Clean(abs))
		if info, statErr := f.cache.Stat(resolved); statErr == nil &&
			info.Mode.IsDir() {
			baseDirs = append(baseDirs, resolved)
		} else {
			baseDirs = append(baseDirs, filepath.Dir(resolved))
		}
	}

	commonBase, ok := commonParentDir(baseDirs)
	if !ok {
		return "", nil
	}

	existingBase := f.nearestExistingDir(commonBase)
	boundary, err := f.cache.ResolveBoundary(existingBase)
	if err != nil {
		return "", err
	}
	return filepath.Clean(boundary.RootDir), nil
}

func (f *fileFinder) nearestExistingDir(dir string) string {
	cur := filepath.Clean(dir)
	for {
		if info, err := f.cache.Stat(cur); err == nil && info.Mode.IsDir() {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return cur
		}
		cur = parent
	}
}

func commonParentDir(dirs []string) (string, bool) {
	if len(dirs) == 0 {
		return "", false
	}
	common := filepath.Clean(dirs[0])
	for _, d := range dirs[1:] {
		cleanD := filepath.Clean(d)
		for !isWithinBoundary(common, cleanD) {
			parent := filepath.Dir(common)
			if parent == common {
				return "", false
			}
			common = parent
		}
	}
	return common, true
}

func (f *fileFinder) bestEffortRelPath(
	projectRoot string,
	evalProjectRoot string,
	targetPath string,
) string {
	absTarget := filepath.Clean(targetPath)
	if !filepath.IsAbs(absTarget) {
		if abs, err := f.cache.Abs(targetPath); err == nil {
			absTarget = filepath.Clean(abs)
		}
	}

	cleanRoot := filepath.Clean(projectRoot)
	if absTarget == cleanRoot {
		return ""
	}
	if rel, ok := relUnderBaseDir(cleanRoot, absTarget); ok {
		return rel
	}

	if evalProjectRoot != "" {
		evalTarget := f.resolveBestEffortEvalPath(absTarget)
		if evalTarget == evalProjectRoot {
			return ""
		}
		if rel, ok := relUnderBaseDir(evalProjectRoot, evalTarget); ok {
			return rel
		}
	}

	return fs.NormalizePath(absTarget, false)
}

func (f *fileFinder) resolveBestEffortEvalPath(absTarget string) string {
	cur := filepath.Clean(absTarget)
	var tail []string
	for {
		evalCur := f.cache.EvalBoundaryRoot(cur)
		if evalCur != cur {
			for _, part := range slices.Backward(tail) {
				evalCur = filepath.Join(evalCur, part)
			}
			return filepath.Clean(evalCur)
		}
		if meta, err := f.cache.Lstat(cur); err == nil &&
			meta.Mode&iofs.ModeSymlink == 0 {
			return filepath.Clean(absTarget)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return filepath.Clean(absTarget)
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
	}
}

func (f *fileFinder) IsForceExcludedPath(path string) bool {
	if path == "" {
		return false
	}
	if f.filter.IsForceExcludedRaw(path) {
		return true
	}
	root, err := f.ResolveProjectRoot([]string{path})
	if err != nil || root == "" {
		return f.filter.IsForceExcluded(path, false)
	}
	evalRoot := f.cache.EvalBoundaryRoot(root)
	rel := f.bestEffortRelPath(root, evalRoot, path)
	return f.filter.IsForceExcluded(rel, false)
}
