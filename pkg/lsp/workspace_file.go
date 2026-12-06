// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
	"go.lsp.dev/uri"
)

type workspaceFile struct {
	CanonPath string
	URI       uri.URI
	Buf       *stream.HashedBuffer
	AST       dmlast.File
	Inspector *dmlast.Inspector
	Symbols   *FileSymbols
}

func loadWorkspaceFile(
	ctx context.Context,
	fsCache *FsCache,
	pathOrURI string,
) (*workspaceFile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	canon, err := CanonicalPath(pathOrURI)
	if err != nil {
		return nil, err
	}
	buf, tree, insp, syms, err := fsCache.GetOrParseWithInspector(canon)
	if err != nil {
		return nil, err
	}
	return &workspaceFile{
		CanonPath: canon,
		URI:       uri.File(canon),
		Buf:       buf,
		AST:       tree,
		Inspector: insp,
		Symbols:   syms,
	}, nil
}
