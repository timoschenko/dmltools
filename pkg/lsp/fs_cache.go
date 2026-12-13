// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"fmt"
	iofs "io/fs"
	"slices"
	"sync"
	"time"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/fs/lookup"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

// FsCache is a thread-safe in-memory file overlay cache implementing
// lookup.FileSystem. Open editor buffers override on-disk files, and disk
// accesses delegate through lookup.Cache and lookup.FileSystem.
type FsCache struct {
	mu          sync.RWMutex
	overlay     map[string]*FileEntry
	diskParsed  map[string]diskCacheEntry
	baseFS      lookup.FileSystem
	lookupCache lookup.Cache
}

var _ lookup.FileSystem = (*FsCache)(nil)

// FsCacheOption configures an FsCache instance.
type FsCacheOption func(*FsCache)

// WithBaseFS overrides the backing filesystem used for non-overlay files.
func WithBaseFS(fsys lookup.FileSystem) FsCacheOption {
	return func(c *FsCache) {
		if fsys != nil {
			c.baseFS = fsys
		}
	}
}

// NewFsCache creates a new empty file overlay cache.
func NewFsCache(opts ...FsCacheOption) *FsCache {
	c := &FsCache{
		overlay:    make(map[string]*FileEntry),
		diskParsed: make(map[string]diskCacheEntry),
		baseFS:     lookup.NewOSFileSystem(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	c.lookupCache = lookup.NewCache(lookup.WithFileSystem(c))
	return c
}

// LookupCache returns the lookup.Cache backed by this overlay-aware filesystem.
func (c *FsCache) LookupCache() lookup.Cache {
	return c.lookupCache
}

// Open registers an in-memory document buffer for the given path or URI.
func (c *FsCache) Open(pathOrURI string, version int32, content string) error {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return err
	}

	c.mu.Lock()
	c.overlay[canonical] = &FileEntry{
		Path:        canonical,
		Version:     version,
		Content:     content,
		Buffer:      stream.NewHashedBufferFromString(canonical, content),
		modTime:     time.Now(),
		lineOffsets: computeLineOffsets(content),
	}
	delete(c.diskParsed, canonical)
	c.mu.Unlock()

	c.lookupCache.Invalidate(canonical)
	return nil
}

// Close removes an in-memory document buffer for the given path or URI.
func (c *FsCache) Close(pathOrURI string) error {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return err
	}

	c.mu.Lock()
	delete(c.overlay, canonical)
	delete(c.diskParsed, canonical)
	c.mu.Unlock()

	c.lookupCache.Invalidate(canonical)
	return nil
}

// HasOverlay reports whether the specified path or URI is opened in memory.
func (c *FsCache) HasOverlay(pathOrURI string) bool {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	_, ok := c.overlay[canonical]
	return ok
}

// Get retrieves a snapshot of the in-memory FileEntry, if present.
func (c *FsCache) Get(pathOrURI string) (*FileEntry, bool) {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return nil, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.overlay[canonical]
	if !ok {
		return nil, false
	}

	clone := *entry
	return &clone, true
}

// ApplyFull replaces the entire document buffer with newText.
func (c *FsCache) ApplyFull(
	pathOrURI string,
	version int32,
	newText string,
) error {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return err
	}

	c.mu.Lock()
	entry, ok := c.overlay[canonical]
	if !ok {
		c.mu.Unlock()
		return fmt.Errorf("file not open in cache: %s", canonical)
	}

	entry.Version = version
	entry.SetContent(newText)
	c.mu.Unlock()

	c.lookupCache.Invalidate(canonical)
	return nil
}

// ApplyPartial replaces the specified Range with replacement in the buffer.
func (c *FsCache) ApplyPartial(
	pathOrURI string,
	version int32,
	rng protocol.Range,
	replacement string,
) error {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return err
	}

	c.mu.Lock()
	entry, ok := c.overlay[canonical]
	if !ok {
		c.mu.Unlock()
		return fmt.Errorf("file not open in cache: %s", canonical)
	}

	entry.Version = version
	editErr := entry.ApplyEdit(rng, replacement)
	c.mu.Unlock()

	if editErr == nil {
		c.lookupCache.Invalidate(canonical)
	}
	return editErr
}

// ApplyChange applies a TextDocumentContentChangeEvent (partial or full) to the buffer.
func (c *FsCache) ApplyChange(
	pathOrURI string,
	version int32,
	change protocol.TextDocumentContentChangeEvent,
) error {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return err
	}

	c.mu.Lock()
	entry, ok := c.overlay[canonical]
	if !ok {
		c.mu.Unlock()
		return fmt.Errorf("file not open in cache: %s", canonical)
	}

	entry.Version = version

	var applyErr error
	switch ch := change.(type) {
	case *protocol.TextDocumentContentChangePartial:
		applyErr = entry.ApplyEdit(ch.Range, ch.Text)
	case *protocol.TextDocumentContentChangeWholeDocument:
		entry.SetContent(ch.Text)
	default:
		applyErr = fmt.Errorf("unsupported change event type: %T", change)
	}
	c.mu.Unlock()

	if applyErr == nil {
		c.lookupCache.Invalidate(canonical)
	}
	return applyErr
}

// ReadFile implements lookup.FileSystem. If present in memory, it returns
// the in-memory content; otherwise, it delegates to the underlying filesystem.
func (c *FsCache) ReadFile(pathOrURI string) ([]byte, error) {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return nil, err
	}

	c.mu.RLock()
	entry, ok := c.overlay[canonical]
	if ok {
		content := []byte(entry.Content)
		c.mu.RUnlock()
		return content, nil
	}
	c.mu.RUnlock()

	return c.baseFS.ReadFile(canonical)
}

// Stat implements lookup.FileSystem. If present in memory, it returns
// metadata derived from the FileEntry; otherwise, it queries the underlying filesystem.
func (c *FsCache) Stat(pathOrURI string) (lookup.FileMeta, error) {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return lookup.FileMeta{}, err
	}

	c.mu.RLock()
	entry, ok := c.overlay[canonical]
	if ok {
		meta := entry.toFileMeta()
		c.mu.RUnlock()
		return meta, nil
	}
	c.mu.RUnlock()

	return c.baseFS.Stat(canonical)
}

// Lstat implements lookup.FileSystem. If present in memory, it returns
// metadata derived from the FileEntry; otherwise, it queries the underlying filesystem.
func (c *FsCache) Lstat(pathOrURI string) (lookup.FileMeta, error) {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return lookup.FileMeta{}, err
	}

	c.mu.RLock()
	entry, ok := c.overlay[canonical]
	if ok {
		meta := entry.toFileMeta()
		c.mu.RUnlock()
		return meta, nil
	}
	c.mu.RUnlock()

	return c.baseFS.Lstat(canonical)
}

// ReadDir implements lookup.FileSystem by delegating to the underlying filesystem.
func (c *FsCache) ReadDir(path string) ([]iofs.DirEntry, error) {
	canonical, err := CanonicalPath(path)
	if err != nil {
		return c.baseFS.ReadDir(path)
	}
	return c.baseFS.ReadDir(canonical)
}

// EvalSymlinks implements lookup.FileSystem, resolving on-disk symlinks or
// returning the canonical path for in-memory-only overlay documents.
func (c *FsCache) EvalSymlinks(path string) (string, error) {
	canonical, err := CanonicalPath(path)
	if err != nil {
		return "", err
	}

	resolved, evalErr := c.baseFS.EvalSymlinks(canonical)
	if evalErr == nil {
		return resolved, nil
	}

	if c.HasOverlay(canonical) {
		return canonical, nil
	}

	return "", evalErr
}

// Abs implements lookup.FileSystem using CanonicalPath.
func (c *FsCache) Abs(path string) (string, error) {
	return CanonicalPath(path)
}

// Geteuid implements lookup.FileSystem by delegating to the underlying filesystem.
func (c *FsCache) Geteuid() int {
	return c.baseFS.Geteuid()
}

// SetAST stores the parsed AST for an open document buffer and clears stale
// symbols.
func (c *FsCache) SetAST(pathOrURI string, tree dmlast.File) error {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.overlay[canonical]
	if !ok {
		return fmt.Errorf("file not open in cache: %s", canonical)
	}

	entry.AST = tree
	entry.inspector = nil
	entry.Symbols = nil
	entry.semanticSpans = nil
	entry.docSymbols = nil
	entry.diagnostics = nil
	return nil
}

// SetASTIfMatch stores the parsed AST for an open document buffer and clears
// stale symbols only if the buffer is still open with expectedHash.
func (c *FsCache) SetASTIfMatch(
	pathOrURI string,
	expectedHash stream.Hash,
	tree dmlast.File,
) bool {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.overlay[canonical]
	if !ok || entry.Buffer == nil || entry.Buffer.Hash() != expectedHash {
		return false
	}

	entry.AST = tree
	entry.inspector = nil
	entry.Symbols = nil
	entry.semanticSpans = nil
	entry.docSymbols = nil
	entry.diagnostics = nil
	return true
}

// HasOverlayWithHash reports whether pathOrURI is open in memory with
// expectedHash.
func (c *FsCache) HasOverlayWithHash(
	pathOrURI string,
	expectedHash stream.Hash,
) bool {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.overlay[canonical]
	return ok && entry.Buffer != nil && entry.Buffer.Hash() == expectedHash
}

// GetAST retrieves the cached AST for an open document buffer, if present.
func (c *FsCache) GetAST(pathOrURI string) (dmlast.File, bool) {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return nil, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.overlay[canonical]
	if !ok || entry.AST == nil {
		return nil, false
	}

	return entry.AST, true
}

// OpenPaths returns a sorted list of canonical paths for all open overlay
// documents.
func (c *FsCache) OpenPaths() []string {
	c.mu.RLock()
	paths := make([]string, 0, len(c.overlay))
	for p := range c.overlay {
		paths = append(paths, p)
	}
	c.mu.RUnlock()
	slices.Sort(paths)
	return paths
}

// ByteOffsetAt converts an LSP UTF-16 Position into a clamped UTF-8 byte
// offset for pathOrURI (reading from overlay or falling back to content).
func (c *FsCache) ByteOffsetAt(
	pathOrURI string,
	fallbackContent string,
	pos protocol.Position,
) (int, bool) {
	if entry, ok := c.Get(pathOrURI); ok {
		return byteOffsetInContent(entry.Content, entry.lineOffsets, pos)
	}
	offsets := computeLineOffsets(fallbackContent)
	return byteOffsetInContent(fallbackContent, offsets, pos)
}

func (c *FsCache) byteOffsetForHash(
	pathOrURI string,
	fallbackContent string,
	expectedHash stream.Hash,
	pos protocol.Position,
) (int, bool) {
	if entry, ok := c.Get(pathOrURI); ok &&
		entry.Buffer != nil && entry.Buffer.Hash() == expectedHash {
		return byteOffsetInContent(entry.Content, entry.lineOffsets, pos)
	}
	offsets := computeLineOffsets(fallbackContent)
	return byteOffsetInContent(fallbackContent, offsets, pos)
}

// GetOrParse returns the hashed buffer, parsed AST, and extracted FileSymbols
// for pathOrURI (either an open overlay or a disk file), reusing cached
// AST/symbols whenever the content hash is unchanged.
func (c *FsCache) GetOrParse(
	pathOrURI string,
) (*stream.HashedBuffer, dmlast.File, *FileSymbols, error) {
	data, err := c.loadCachedArtifacts(
		pathOrURI,
		artifactAST|artifactSymbols,
	)
	if err != nil {
		return nil, nil, nil, err
	}
	return data.buf, data.ast, data.symbols, nil
}

// GetOrParseWithInspector returns the hashed buffer, parsed AST, AST
// Inspector, and extracted FileSymbols for pathOrURI, reusing cached values
// whenever the content hash is unchanged.
func (c *FsCache) GetOrParseWithInspector(
	pathOrURI string,
) (*stream.HashedBuffer, dmlast.File, *dmlast.Inspector, *FileSymbols, error) {
	data, err := c.loadCachedArtifacts(
		pathOrURI,
		artifactAST|artifactInspector|artifactSymbols,
	)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return data.buf, data.ast, data.inspector, data.symbols, nil
}

func (c *FsCache) loadCachedArtifacts(
	pathOrURI string,
	want cacheArtifacts,
) (parsedCacheData, error) {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return parsedCacheData{}, err
	}
	docURI := uri.File(canonical)

	c.mu.RLock()
	if entry, inOverlay := c.overlay[canonical]; inOverlay {
		data := dataFromOverlay(entry)
		content := entry.Content
		c.mu.RUnlock()

		if data.buf == nil {
			data.buf = stream.NewHashedBufferFromString(canonical, content)
		}
		targetHash := data.buf.Hash()
		if hasAllArtifacts(data, want) {
			return data, nil
		}

		computeMissingArtifacts(&data, docURI, want)
		return c.commitOverlayArtifacts(
			canonical,
			docURI,
			targetHash,
			want,
			data,
		), nil
	}
	c.mu.RUnlock()

	rawBytes, err := c.baseFS.ReadFile(canonical)
	if err != nil {
		return parsedCacheData{}, err
	}
	buf := stream.NewHashedBufferFromString(canonical, string(rawBytes))
	return c.loadDiskArtifacts(canonical, docURI, buf, want), nil
}

func (c *FsCache) loadDiskArtifacts(
	canonical string,
	docURI uri.URI,
	buf *stream.HashedBuffer,
	want cacheArtifacts,
) parsedCacheData {
	hash := buf.Hash()

	data := parsedCacheData{buf: buf}
	c.mu.RLock()
	cached, ok := c.diskParsed[canonical]
	c.mu.RUnlock()
	if ok && cached.hash == hash {
		data = dataFromDisk(cached)
		if data.buf == nil {
			data.buf = buf
		}
		if hasAllArtifacts(data, want) {
			return data
		}
	}

	computeMissingArtifacts(&data, docURI, want)
	return c.commitDiskArtifacts(canonical, docURI, hash, want, data)
}

func (c *FsCache) commitOverlayArtifacts(
	canonical string,
	docURI uri.URI,
	targetHash stream.Hash,
	want cacheArtifacts,
	data parsedCacheData,
) parsedCacheData {
	c.mu.Lock()
	cur, ok := c.overlay[canonical]
	if !ok {
		c.mu.Unlock()
		return data
	}
	if cur.Buffer == nil {
		cur.Buffer = data.buf
	}
	if cur.Buffer.Hash() != targetHash {
		c.mu.Unlock()
		return data
	}
	if cur.AST == nil || cur.AST == data.ast {
		merged := mergeOverlayData(cur, data)
		c.mu.Unlock()
		return merged
	}
	// Another goroutine installed a different AST for the same hash; derive
	// missing artifacts from cur.AST so all cached artifacts share one AST.
	curData := dataFromOverlay(cur)
	c.mu.Unlock()

	computeMissingArtifacts(&curData, docURI, want)

	c.mu.Lock()
	if cur2, ok := c.overlay[canonical]; ok &&
		cur2.Buffer != nil &&
		cur2.Buffer.Hash() == targetHash &&
		cur2.AST == curData.ast {
		curData = mergeOverlayData(cur2, curData)
	}
	c.mu.Unlock()
	return curData
}

func (c *FsCache) commitDiskArtifacts(
	canonical string,
	docURI uri.URI,
	hash stream.Hash,
	want cacheArtifacts,
	data parsedCacheData,
) parsedCacheData {
	c.mu.Lock()
	if _, opened := c.overlay[canonical]; opened {
		c.mu.Unlock()
		return data
	}
	if cur, ok := c.diskParsed[canonical]; ok && cur.hash == hash {
		if cur.ast == nil || cur.ast == data.ast {
			merged := mergeDiskEntry(&cur, data)
			c.diskParsed[canonical] = cur
			c.mu.Unlock()
			return merged
		}
		curData := dataFromDisk(cur)
		if curData.buf == nil {
			curData.buf = data.buf
		}
		c.mu.Unlock()

		computeMissingArtifacts(&curData, docURI, want)

		c.mu.Lock()
		if _, opened := c.overlay[canonical]; !opened {
			if cur2, ok := c.diskParsed[canonical]; ok &&
				cur2.hash == hash &&
				cur2.ast == curData.ast {
				curData = mergeDiskEntry(&cur2, curData)
				c.diskParsed[canonical] = cur2
			}
		}
		c.mu.Unlock()
		return curData
	}
	c.diskParsed[canonical] = diskCacheEntry{
		hash:          hash,
		buf:           data.buf,
		ast:           data.ast,
		inspector:     data.inspector,
		symbols:       data.symbols,
		semanticSpans: data.semanticSpans,
		docSymbols:    data.docSymbols,
		diagnostics:   data.diagnostics,
	}
	c.mu.Unlock()
	return data
}

func (c *FsCache) getOrComputeSemanticSpans(
	pathOrURI string,
) ([]semanticSpan, error) {
	data, err := c.loadCachedArtifacts(
		pathOrURI,
		artifactAST|artifactSymbols|artifactSemanticSpans,
	)
	if err != nil {
		return nil, err
	}
	return data.semanticSpans, nil
}

func (c *FsCache) getOrComputeDocumentSymbols(
	pathOrURI string,
) ([]protocol.DocumentSymbol, error) {
	data, err := c.loadCachedArtifacts(
		pathOrURI,
		artifactAST|artifactDocSymbols,
	)
	if err != nil {
		return nil, err
	}
	return data.docSymbols, nil
}

func cloneDiagnostics(diags []protocol.Diagnostic) []protocol.Diagnostic {
	cloned := slices.Clone(diags)
	if cloned == nil {
		return []protocol.Diagnostic{}
	}
	return cloned
}

func (c *FsCache) getOrComputeOverlayDiagnostics(
	pathOrURI string,
	expectedHash stream.Hash,
) ([]protocol.Diagnostic, bool) {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return nil, false
	}
	docURI := uri.File(canonical)

	c.mu.RLock()
	entry, inOverlay := c.overlay[canonical]
	if !inOverlay || entry.Buffer == nil ||
		entry.Buffer.Hash() != expectedHash {
		c.mu.RUnlock()
		return nil, false
	}
	data := dataFromOverlay(entry)
	c.mu.RUnlock()

	if !hasAllArtifacts(data, artifactAST|artifactDiagnostics) {
		computeMissingArtifacts(
			&data,
			docURI,
			artifactAST|artifactDiagnostics,
		)
		data = c.commitOverlayArtifacts(
			canonical,
			docURI,
			expectedHash,
			artifactAST|artifactDiagnostics,
			data,
		)
	}
	if !c.HasOverlayWithHash(canonical, expectedHash) {
		return nil, false
	}
	return cloneDiagnostics(data.diagnostics), true
}

func (c *FsCache) getOrComputeDiagnostics(
	pathOrURI string,
	previousResultID string,
) (string, []protocol.Diagnostic, bool, error) {
	canonical, err := CanonicalPath(pathOrURI)
	if err != nil {
		return "", nil, false, err
	}
	docURI := uri.File(canonical)

	c.mu.RLock()
	if entry, inOverlay := c.overlay[canonical]; inOverlay {
		data := dataFromOverlay(entry)
		content := entry.Content
		c.mu.RUnlock()

		if data.buf == nil {
			data.buf = stream.NewHashedBufferFromString(canonical, content)
		}
		targetHash := data.buf.Hash()
		resultID := formatDiagnosticResultID(targetHash)
		if previousResultID != "" && resultID == previousResultID {
			return resultID, nil, true, nil
		}
		if !hasAllArtifacts(data, artifactAST|artifactDiagnostics) {
			computeMissingArtifacts(
				&data,
				docURI,
				artifactAST|artifactDiagnostics,
			)
			data = c.commitOverlayArtifacts(
				canonical,
				docURI,
				targetHash,
				artifactAST|artifactDiagnostics,
				data,
			)
		}
		return resultID, cloneDiagnostics(data.diagnostics), false, nil
	}
	c.mu.RUnlock()

	rawBytes, err := c.baseFS.ReadFile(canonical)
	if err != nil {
		return "", nil, false, err
	}
	buf := stream.NewHashedBufferFromString(canonical, string(rawBytes))
	resultID := formatDiagnosticResultID(buf.Hash())
	if previousResultID != "" && resultID == previousResultID {
		return resultID, nil, true, nil
	}
	data := c.loadDiskArtifacts(
		canonical,
		docURI,
		buf,
		artifactAST|artifactDiagnostics,
	)
	return resultID, cloneDiagnostics(data.diagnostics), false, nil
}
