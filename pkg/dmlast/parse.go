// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"os"
	"path/filepath"

	"github.com/timoschenko/dmltools/pkg/dmlex"
	"github.com/timoschenko/dmltools/pkg/fs/stream"
)

// ParseFile reads path from disk and parses it according to mode.
func ParseFile(path string, mode ParseMode) (File, error) {
	//nolint:gosec // path is caller-supplied DML source file
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	return ParseBytes(path, data, mode), nil
}

// ParseBytes parses raw DML source bytes with filename according to mode.
func ParseBytes(filename string, src []byte, mode ParseMode) File {
	return ParseString(filename, string(src), mode)
}

// ParseString parses a DML source string with filename according to mode.
func ParseString(filename, src string, mode ParseMode) File {
	buf := stream.NewHashedBufferFromString(filename, src)
	return ParseBuffer(buf, mode)
}

// ParseBuffer parses an existing stream.HashedBuffer according to mode without
// copying the underlying source text. ParseBuffer advances buf's stream cursor,
// so callers sharing or reusing a buffer should pass buf.Clone().
func ParseBuffer(buf *stream.HashedBuffer, mode ParseMode) File {
	if buf == nil {
		return &fileNode{source: NewSource("", "", stream.Hash{})}
	}
	filename := buf.GetSourceName()
	errListener := dmlex.NewErrorListener(filename, 0)
	dmlexFile := dmlex.ParseStream(buf, errListener)
	dmlTree := dmlexFile.Parser.Dml()

	src := NewSource(filename, buf.GetRawString(), buf.Hash())
	return buildFile(dmlexFile, dmlTree, errListener, src, mode)
}
