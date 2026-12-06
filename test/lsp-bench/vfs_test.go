// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lspbench_test

import (
	"embed"
	iofs "io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/fs/lookup"
	"github.com/timoschenko/dmltools/pkg/lsp"
)

//go:embed testdata/*.dml
var embeddedDML embed.FS

const (
	virtualWorkspaceRoot = "/workspace"
	virtualSimicsDMLRoot = "/simics/dml"
	virtualSharedRoot    = "/workspace/shared"
	virtualLibsRoot      = "/workspace/libs"
	virtualDevicePath    = "/workspace/devices/basic/basic_device.dml"
	virtualRegsPath      = "/workspace/libs/hw/regs.dml"
	virtualTypesPath     = "/workspace/shared/common/types.dml"
	virtualBuiltinsPath  = "/simics/dml/1.4/dml-builtins.dml"
	vfsUID               = 1000
)

type virtualFileSpec struct {
	embedPath   string
	virtualPath string
}

var benchFiles = []virtualFileSpec{
	{
		embedPath:   "testdata/basic_device.dml",
		virtualPath: virtualDevicePath,
	},
	{
		embedPath:   "testdata/regs.dml",
		virtualPath: virtualRegsPath,
	},
	{
		embedPath:   "testdata/types.dml",
		virtualPath: virtualTypesPath,
	},
	{
		embedPath:   "testdata/dml-builtins.dml",
		virtualPath: virtualBuiltinsPath,
	},
}

type vfsNode struct {
	meta     lookup.FileMeta
	content  []byte
	children map[string]*vfsNode
}

type vfsDirEntry struct {
	meta lookup.FileMeta
}

func (e vfsDirEntry) Name() string {
	return e.meta.Name
}

func (e vfsDirEntry) IsDir() bool {
	return e.meta.Mode.IsDir()
}

func (e vfsDirEntry) Type() iofs.FileMode {
	return e.meta.Mode.Type()
}

func (e vfsDirEntry) Info() (iofs.FileInfo, error) {
	return vfsFileInfo{meta: e.meta}, nil
}

type vfsFileInfo struct {
	meta lookup.FileMeta
}

func (i vfsFileInfo) Name() string {
	return i.meta.Name
}

func (i vfsFileInfo) Size() int64 {
	return i.meta.Size
}

func (i vfsFileInfo) Mode() iofs.FileMode {
	return i.meta.Mode
}

func (i vfsFileInfo) ModTime() time.Time {
	return i.meta.ModTime
}

func (i vfsFileInfo) IsDir() bool {
	return i.meta.Mode.IsDir()
}

func (i vfsFileInfo) Sys() any {
	return nil
}

// embedVFS is an in-memory lookup.FileSystem backed by embedded DML fixtures.
type embedVFS struct {
	nodes     map[string]*vfsNode
	nextInode uint64
	modTime   time.Time
}

var _ lookup.FileSystem = (*embedVFS)(nil)

func newEmbedVFS(t *testing.T) *embedVFS {
	t.Helper()
	v := &embedVFS{
		nodes:   make(map[string]*vfsNode),
		modTime: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	for _, spec := range benchFiles {
		data, err := embeddedDML.ReadFile(spec.embedPath)
		if err != nil {
			t.Fatalf("read embedded %s: %v", spec.embedPath, err)
		}
		v.addFile(t, spec.virtualPath, data)
	}
	return v
}

func mustCanonPath(t *testing.T, path string) string {
	t.Helper()
	canon, err := lsp.CanonicalPath(path)
	if err != nil {
		t.Fatalf("CanonicalPath(%q): %v", path, err)
	}
	return canon
}

func (v *embedVFS) ensureDir(dir string) *vfsNode {
	clean := filepath.Clean(dir)
	if node, ok := v.nodes[clean]; ok {
		return node
	}

	parent := filepath.Dir(clean)
	var parentNode *vfsNode
	if parent != clean {
		parentNode = v.ensureDir(parent)
	}

	v.nextInode++
	name := filepath.Base(clean)
	if clean == string(filepath.Separator) {
		name = clean
	}
	node := &vfsNode{
		meta: lookup.FileMeta{
			Name:      name,
			Mode:      iofs.ModeDir | 0o755,
			ModTime:   v.modTime,
			DeviceID:  1,
			Inode:     v.nextInode,
			UID:       vfsUID,
			HasDevice: true,
			HasInode:  true,
			HasUID:    true,
		},
		children: make(map[string]*vfsNode),
	}
	v.nodes[clean] = node
	if parentNode != nil {
		parentNode.children[name] = node
	}
	return node
}

func (v *embedVFS) addFile(t *testing.T, virtPath string, data []byte) {
	t.Helper()
	canon := mustCanonPath(t, virtPath)
	parentDir := filepath.Dir(canon)
	parentNode := v.ensureDir(parentDir)

	v.nextInode++
	base := filepath.Base(canon)
	node := &vfsNode{
		meta: lookup.FileMeta{
			Name:      base,
			Mode:      0o644,
			Size:      int64(len(data)),
			ModTime:   v.modTime,
			DeviceID:  1,
			Inode:     v.nextInode,
			UID:       vfsUID,
			HasDevice: true,
			HasInode:  true,
			HasUID:    true,
		},
		content: slices.Clone(data),
	}
	v.nodes[canon] = node
	parentNode.children[base] = node
}

func (v *embedVFS) contentFor(t *testing.T, virtPath string) string {
	t.Helper()
	canon := mustCanonPath(t, virtPath)
	node, ok := v.nodes[canon]
	if !ok || node.meta.Mode.IsDir() {
		t.Fatalf("missing virtual file %q", virtPath)
	}
	return string(node.content)
}

func (v *embedVFS) Stat(path string) (lookup.FileMeta, error) {
	canon, err := lsp.CanonicalPath(path)
	if err != nil {
		return lookup.FileMeta{}, err
	}
	node, ok := v.nodes[canon]
	if !ok {
		return lookup.FileMeta{}, os.ErrNotExist
	}
	return node.meta, nil
}

func (v *embedVFS) Lstat(path string) (lookup.FileMeta, error) {
	return v.Stat(path)
}

func (v *embedVFS) ReadDir(path string) ([]iofs.DirEntry, error) {
	canon, err := lsp.CanonicalPath(path)
	if err != nil {
		return nil, err
	}
	node, ok := v.nodes[canon]
	if !ok {
		return nil, os.ErrNotExist
	}
	if !node.meta.Mode.IsDir() {
		return nil, os.ErrInvalid
	}

	names := make([]string, 0, len(node.children))
	for name := range node.children {
		names = append(names, name)
	}
	slices.Sort(names)

	entries := make([]iofs.DirEntry, 0, len(names))
	for _, name := range names {
		entries = append(entries, vfsDirEntry{meta: node.children[name].meta})
	}
	return entries, nil
}

func (v *embedVFS) ReadFile(path string) ([]byte, error) {
	canon, err := lsp.CanonicalPath(path)
	if err != nil {
		return nil, err
	}
	node, ok := v.nodes[canon]
	if !ok {
		return nil, os.ErrNotExist
	}
	if node.meta.Mode.IsDir() {
		return nil, os.ErrInvalid
	}
	return slices.Clone(node.content), nil
}

func (v *embedVFS) EvalSymlinks(path string) (string, error) {
	canon, err := lsp.CanonicalPath(path)
	if err != nil {
		return "", err
	}
	if _, ok := v.nodes[canon]; !ok {
		return "", os.ErrNotExist
	}
	return canon, nil
}

func (v *embedVFS) Abs(path string) (string, error) {
	return lsp.CanonicalPath(path)
}

func (v *embedVFS) Geteuid() int {
	return vfsUID
}
