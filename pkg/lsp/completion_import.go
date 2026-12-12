// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"fmt"
	iofs "io/fs"
	"path/filepath"
	"strings"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

func completeImportPaths(
	fsCache *FsCache,
	wf *workspaceFile,
	workspaceRoot string,
	cfg *Config,
	cctx completionContext,
) []protocol.CompletionItem {
	if fsCache == nil || wf == nil {
		return nil
	}

	candidateDirs := importSearchCandidateDirs(
		wf.CanonPath,
		workspaceRoot,
		cfg,
		cctx.importDirPrefix,
	)
	if len(candidateDirs) == 0 {
		return nil
	}

	openPaths := fsCache.OpenPaths()
	seenLabels := make(map[string]struct{})
	var items []protocol.CompletionItem

	addCandidate := func(
		label string,
		isDir bool,
		fullPath string,
	) {
		if label == "" {
			return
		}
		if _, dup := seenLabels[label]; dup {
			return
		}
		if !isDir && fullPath == wf.CanonPath {
			return
		}
		bucket, ok := matchCompletionPrefix(label, cctx.importSegPrefix)
		if !ok {
			return
		}
		seenLabels[label] = struct{}{}

		kind := protocol.CompletionItemKindFile
		detail := "DML import"
		tier := 1
		if isDir {
			kind = protocol.CompletionItemKindFolder
			detail = "directory"
			tier = 0
		}

		newText := label
		if isDir && cctx.importHasTrailingSlash {
			newText = strings.TrimSuffix(label, "/")
		}

		items = append(items, protocol.CompletionItem{
			Label:  label,
			Kind:   kind,
			Detail: protocol.NewOptional(detail),
			SortText: protocol.NewOptional(
				fmt.Sprintf("%d_%d_%s", bucket, tier, strings.ToLower(label)),
			),
			InsertTextFormat: protocol.InsertTextFormatPlainText,
			TextEdit: &protocol.TextEdit{
				Range:   cctx.replaceRange,
				NewText: newText,
			},
		})
	}

	for _, dir := range candidateDirs {
		entries, err := fsCache.ReadDir(dir)
		if err == nil {
			for _, entry := range entries {
				name := entry.Name()
				if shouldSkipImportEntry(
					name,
					cctx.importDirPrefix,
					cctx.importSegPrefix,
				) {
					continue
				}
				fullPath := filepath.Join(dir, name)
				if canon, cErr := CanonicalPath(fullPath); cErr == nil {
					fullPath = canon
				}

				isDir := entry.IsDir()
				if entry.Type()&iofs.ModeSymlink != 0 {
					if meta, sErr := fsCache.Stat(fullPath); sErr == nil {
						isDir = meta.Mode.IsDir()
					}
				}
				if isDir {
					addCandidate(name+"/", true, fullPath)
					continue
				}
				if strings.HasSuffix(name, ".dml") {
					addCandidate(name, false, fullPath)
				}
			}
		}

		// Surface unsaved overlay .dml files in matching directories.
		canonDir, dirErr := CanonicalPath(dir)
		if dirErr != nil {
			canonDir = filepath.Clean(dir)
		}
		for _, openPath := range openPaths {
			if filepath.Dir(openPath) != canonDir {
				continue
			}
			name := filepath.Base(openPath)
			if shouldSkipImportEntry(
				name,
				cctx.importDirPrefix,
				cctx.importSegPrefix,
			) {
				continue
			}
			if strings.HasSuffix(name, ".dml") {
				addCandidate(name, false, openPath)
			}
		}
	}

	return items
}

func shouldSkipImportEntry(name, dirPrefix, segPrefix string) bool {
	if name == "" || name == "." || name == ".." || name == ".git" {
		return true
	}
	if strings.HasPrefix(name, ".") && !strings.HasPrefix(segPrefix, ".") {
		return true
	}
	if dirPrefix == "" && name == dmlast.SupportedDmlVersion {
		return true
	}
	return false
}

func importSearchCandidateDirs(
	currentPath string,
	workspaceRoot string,
	cfg *Config,
	dirPrefix string,
) []string {
	var searchDirs []string
	seenSearch := make(map[string]struct{})
	addSearch := func(dir string) {
		if dir == "" {
			return
		}
		if _, ok := seenSearch[dir]; ok {
			return
		}
		seenSearch[dir] = struct{}{}
		searchDirs = append(searchDirs, dir)
	}

	var importingDir string
	if currentPath != "" {
		importingDir = filepath.Dir(currentPath)
		addSearch(importingDir)
	}
	if currentPath != "" {
		for _, incDir := range cfg.IncludesForFile(
			currentPath,
			workspaceRoot,
		) {
			addSearch(incDir)
		}
	}
	if workspaceRoot != "" {
		if wsPath, err := CanonicalPath(workspaceRoot); err == nil {
			addSearch(wsPath)
		}
	}

	relNative := ""
	if dirPrefix != "" {
		relNative = filepath.FromSlash(strings.TrimSuffix(dirPrefix, "/"))
	}

	var out []string
	seenOut := make(map[string]struct{})
	addOut := func(dir string) {
		if dir == "" {
			return
		}
		clean := filepath.Clean(dir)
		if _, ok := seenOut[clean]; ok {
			return
		}
		seenOut[clean] = struct{}{}
		out = append(out, clean)
	}

	if strings.HasPrefix(dirPrefix, "./") {
		if importingDir == "" {
			return nil
		}
		addOut(filepath.Join(importingDir, relNative))
		return out
	}

	if strings.HasPrefix(dirPrefix, "../") && importingDir != "" {
		addOut(filepath.Join(importingDir, relNative))
	}

	for _, dir := range searchDirs {
		addOut(filepath.Join(dir, dmlast.SupportedDmlVersion, relNative))
		addOut(filepath.Join(dir, relNative))
	}
	return out
}
