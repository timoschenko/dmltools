// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package test_lookup

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/fs/lookup"
)

func TestSOLIDCompositionAndInjection(t *testing.T) {
	now := time.Unix(1700000000, 0)
	m := buildMockRepo(now)
	m.setFile("/repo/.editorconfig", 0644, 20, 1, 1000, now)
	m.setFile("/repo/sub/main.dml", 0644, 30, 1, 1000, now)

	cache := lookup.NewCache(lookup.WithFileSystem(m))
	filter, err := lookup.NewFilter(
		lookup.WithFileSystem(m),
		lookup.WithInclude(`\.dml$`),
		lookup.WithExclude(`/\.git/`),
	)
	if err != nil {
		t.Fatalf("NewFilter failed: %v", err)
	}
	if !filter.HasInclude() {
		t.Fatal("expected filter.HasInclude() to be true")
	}

	finder1, err := lookup.NewFinder(
		lookup.WithCache(cache),
		lookup.WithFilter(filter),
	)
	if err != nil {
		t.Fatalf("NewFinder 1 failed: %v", err)
	}
	finder2, err := lookup.NewFinder(
		lookup.WithCache(cache),
		lookup.WithFilter(filter),
	)
	if err != nil {
		t.Fatalf("NewFinder 2 failed: %v", err)
	}

	if finder1.Cache() != cache || finder1.Filter() != filter {
		t.Fatal("expected finder1 to expose injected Cache and Filter")
	}

	collected, err := finder1.Collect([]string{"/repo"})
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}
	if len(collected) != 1 ||
		collected[0] != filepath.Clean("/repo/sub/main.dml") {
		t.Fatalf("unexpected collected files: %v", collected)
	}

	// finder2 shares the same Cache instance as finder1.
	chain, err := finder2.FindChain(
		"/repo/sub/main.dml",
		lookup.FileEditorConfig,
	)
	if err != nil {
		t.Fatalf("FindChain failed: %v", err)
	}
	if len(chain) != 1 ||
		chain[0].Path != filepath.Clean("/repo/.editorconfig") {
		t.Fatalf("unexpected chain: %+v", chain)
	}
	if cache.Stats().DirHits == 0 {
		t.Errorf("expected shared cache hits between finder1 and finder2")
	}
}

func TestFindChainAndFindNearest_OrderingAndNames(t *testing.T) {
	now := time.Unix(1700000000, 0)
	m := buildMockRepo(now)
	m.setFile("/outside/.editorconfig", 0644, 10, 1, 1000, now)
	m.setFile("/repo/.editorconfig", 0644, 20, 1, 1000, now)
	m.setFile("/repo/.gitignore", 0644, 15, 1, 1000, now)
	m.setFile("/repo/sub/.editorconfig", 0644, 25, 1, 1000, now)
	m.setFile("/repo/sub/deep/main.dml", 0644, 40, 1, 1000, now)

	finder, err := lookup.NewFinder(lookup.WithFileSystem(m))
	if err != nil {
		t.Fatalf("NewFinder failed: %v", err)
	}

	chain, err := finder.FindChain(
		"/repo/sub/deep/main.dml",
		lookup.FileEditorConfig,
		lookup.FileGitIgnore,
	)
	if err != nil {
		t.Fatalf("FindChain failed: %v", err)
	}
	wantPaths := []string{
		filepath.Clean("/repo/.editorconfig"),
		filepath.Clean("/repo/.gitignore"),
		filepath.Clean("/repo/sub/.editorconfig"),
	}
	if len(chain) != len(wantPaths) {
		t.Fatalf(
			"got %d files (%v), want %d",
			len(chain),
			chain,
			len(wantPaths),
		)
	}
	for i, want := range wantPaths {
		if chain[i].Path != want {
			t.Errorf("chain[%d].Path = %q, want %q", i, chain[i].Path, want)
		}
	}

	nearest, found, err := finder.FindNearest(
		"/repo/sub/deep",
		lookup.FileEditorConfig,
		lookup.FileGitIgnore,
	)
	if err != nil {
		t.Fatalf("FindNearest failed: %v", err)
	}
	if !found {
		t.Fatal("expected FindNearest to find a file")
	}
	if nearest.Path != filepath.Clean("/repo/sub/.editorconfig") {
		t.Errorf(
			"nearest.Path = %q, want /repo/sub/.editorconfig",
			nearest.Path,
		)
	}
}

func TestFinderCollect(t *testing.T) {
	now := time.Unix(1700000000, 0)
	m := newMockFS("/ws", 1000)
	m.setDir("/", 1, 0, now)
	m.setDir("/ws", 1, 1000, now)
	m.setDir("/ws/.git", 1, 1000, now)
	m.setFile("/ws/.git/hook.dml", 0644, 5, 1, 1000, now)
	m.setDir("/ws/venv", 1, 1000, now)
	m.setFile("/ws/venv/lib.dml", 0644, 5, 1, 1000, now)
	m.setDir("/ws/sub", 1, 1000, now)
	m.setFile("/ws/sub/a.dml", 0644, 5, 1, 1000, now)
	m.setFile("/ws/sub/b.txt", 0644, 5, 1, 1000, now)
	m.setFile("/ws/sub/skip_gen.dml", 0644, 5, 1, 1000, now)
	m.setFile("/ws/root.dml", 0644, 5, 1, 1000, now)
	m.setSymlink("/ws/dirlink", "/ws/sub", 1, 1000, now)
	m.setSymlink("/ws/broken.dml", "/ws/missing.dml", 1, 1000, now)

	type ignoredEvent struct {
		path   string
		isDir  bool
		filter string
	}
	var ignored []ignoredEvent

	finder, err := lookup.NewFinder(
		lookup.WithFileSystem(m),
		lookup.WithInclude(`\.dml$`),
		lookup.WithExclude(`/(\.git|venv)/`),
		lookup.WithForceExclude(`skip_gen`),
	)
	if err != nil {
		t.Fatalf("NewFinder failed: %v", err)
	}
	finder.SetOnIgnore(func(path string, isDir bool, filterName string) {
		ignored = append(ignored, ignoredEvent{path, isDir, filterName})
	})

	files, err := finder.Collect([]string{
		"/ws/root.dml",
		"/ws",
		"/ws/venv/lib.dml",
		"/ws/sub/skip_gen.dml",
	})
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}

	// /ws/venv/lib.dml passed explicitly bypasses --exclude, while skip_gen.dml
	// is skipped by --force-exclude. Directory symlink and broken symlink are skipped.
	want := []string{
		filepath.Clean("/ws/root.dml"),
		filepath.Clean("/ws/sub/a.dml"),
		filepath.Clean("/ws/venv/lib.dml"),
	}
	if !slices.Equal(files, want) {
		t.Fatalf("got %v, want %v", files, want)
	}

	if !slices.Contains(ignored, ignoredEvent{
		path:   filepath.Clean("/ws/sub/b.txt"),
		isDir:  false,
		filter: lookup.FilterInclude,
	}) {
		t.Errorf(
			"expected b.txt to trigger %s ignore event, got %+v",
			lookup.FilterInclude,
			ignored,
		)
	}
	if !slices.Contains(ignored, ignoredEvent{
		path:   filepath.Clean("/ws/venv"),
		isDir:  true,
		filter: lookup.FilterExclude,
	}) {
		t.Errorf(
			"expected venv dir to trigger %s ignore event, got %+v",
			lookup.FilterExclude,
			ignored,
		)
	}

	if _, err := finder.Collect([]string{"/ws/nonexistent.dml"}); err == nil {
		t.Fatal("expected error for non-existent source")
	}

	m.mu.Lock()
	subGitProbes := m.statCalls[filepath.Clean("/ws/sub/.git")]
	subHgProbes := m.statCalls[filepath.Clean("/ws/sub/.hg")]
	m.mu.Unlock()
	if subGitProbes != 0 || subHgProbes != 0 {
		t.Errorf(
			"expected no VCS marker probes on subdirectory during Collect, got .git=%d .hg=%d",
			subGitProbes,
			subHgProbes,
		)
	}
}

func TestFinderCollect_BlackParityEdgeCases(t *testing.T) {
	now := time.Unix(1700000000, 0)

	t.Run("repo under excluded ancestor dir name", func(t *testing.T) {
		m := newMockFS("/linux64/ws", 1000)
		m.setDir("/", 1, 0, now)
		m.setDir("/linux64", 1, 1000, now)
		m.setDir("/linux64/ws", 1, 1000, now)
		m.setDir("/linux64/ws/.git", 1, 1000, now)
		m.setDir("/linux64/ws/src", 1, 1000, now)
		m.setFile("/linux64/ws/src/a.dml", 0644, 5, 1, 1000, now)
		m.setDir("/linux64/ws/venv", 1, 1000, now)
		m.setFile("/linux64/ws/venv/b.dml", 0644, 5, 1, 1000, now)

		finder, err := lookup.NewFinder(
			lookup.WithFileSystem(m),
			lookup.WithInclude(`\.dml$`),
			lookup.WithExclude(`/(\.git|linux64|venv)/`),
		)
		if err != nil {
			t.Fatalf("NewFinder failed: %v", err)
		}

		files, err := finder.Collect([]string{"/linux64/ws"})
		if err != nil {
			t.Fatalf("Collect failed: %v", err)
		}
		want := []string{filepath.Clean("/linux64/ws/src/a.dml")}
		if !slices.Equal(files, want) {
			t.Fatalf("got %v, want %v", files, want)
		}
	})

	t.Run(
		"subdir target, explicit dir, dotdot force-exclude, escaping symlink",
		func(t *testing.T) {
			m := newMockFS("/ws", 1000)
			m.setDir("/", 1, 0, now)
			m.setDir("/outside", 1, 1000, now)
			m.setFile("/outside/ext.dml", 0644, 5, 1, 1000, now)
			m.setDir("/ws", 1, 1000, now)
			m.setDir("/ws/.git", 1, 1000, now)
			m.setFileWithContent(
				"/ws/.gitignore",
				[]byte("git_skip.dml\n"),
				1,
				1000,
				now,
			)
			m.setDir("/ws/sub", 1, 1000, now)
			m.setDir("/ws/sub/gen", 1, 1000, now)
			m.setFile("/ws/sub/gen/g.dml", 0644, 5, 1, 1000, now)
			m.setFile("/ws/sub/keep.dml", 0644, 5, 1, 1000, now)
			m.setFile("/ws/sub/git_skip.dml", 0644, 5, 1, 1000, now)
			m.setSymlink(
				"/ws/sub/escape.dml",
				"/outside/ext.dml",
				1,
				1000,
				now,
			)

			finder, err := lookup.NewFinder(
				lookup.WithFileSystem(m),
				lookup.WithInclude(`\.dml$`),
				lookup.WithExclude(`^/sub/$`),
				lookup.WithExtendExclude(`^/sub/gen/|\.gitignore`),
				lookup.WithForceExclude(`^/sub/gen/`),
				lookup.WithIgnoreFiles(lookup.FileGitIgnore),
			)
			if err != nil {
				t.Fatalf("NewFinder failed: %v", err)
			}

			// Explicit dir /ws/sub is NOT skipped by ^/sub/$, and .gitignore is
			// still loaded despite --extend-exclude matching .gitignore.
			// escape.dml pointing outside /ws is skipped.
			files, err := finder.Collect([]string{"/ws/sub"})
			if err != nil {
				t.Fatalf("Collect(/ws/sub) failed: %v", err)
			}
			want := []string{filepath.Clean("/ws/sub/keep.dml")}
			if !slices.Equal(files, want) {
				t.Fatalf("Collect(/ws/sub) got %v, want %v", files, want)
			}

			// Explicit file with .. segment is force-excluded via ^/sub/gen/.
			explicit, err := finder.Collect(
				[]string{"/ws/sub/../sub/gen/g.dml"},
			)
			if err != nil {
				t.Fatalf("Collect explicit dotdot failed: %v", err)
			}
			if len(explicit) != 0 {
				t.Fatalf(
					"expected dotdot explicit file to be force-excluded, got %v",
					explicit,
				)
			}
		},
	)

	t.Run(
		"symlinked dir, symlinked file, and broken symlink under symlinked parent",
		func(t *testing.T) {
			m := newMockFS("/ws", 1000)
			m.setDir("/", 1, 0, now)
			m.setDir("/ws", 1, 1000, now)
			m.setDir("/ws/.git", 1, 1000, now)
			m.setDir("/ws/sub", 1, 1000, now)
			m.setDir("/ws/sub/gen", 1, 1000, now)
			m.setFile("/ws/sub/gen/g.dml", 0644, 5, 1, 1000, now)
			m.setFile("/ws/sub/keep.dml", 0644, 5, 1, 1000, now)
			m.setSymlink("/linksub", "/ws/sub", 1, 1000, now)
			m.setSymlink("/link_g.dml", "/ws/sub/gen/g.dml", 1, 1000, now)
			m.setSymlink("/linkws", "/ws", 1, 1000, now)
			m.setSymlink("/ws/broken.dml", "/ws/missing.dml", 1, 1000, now)

			finder, err := lookup.NewFinder(
				lookup.WithFileSystem(m),
				lookup.WithInclude(`\.dml$`),
				lookup.WithExclude(`^/sub/gen/`),
				lookup.WithForceExclude(`^/sub/gen/|^/broken\.dml$`),
			)
			if err != nil {
				t.Fatalf("NewFinder failed: %v", err)
			}

			// Symlinked directory /linksub -> /ws/sub resolves project root /ws.
			root, err := finder.ResolveProjectRoot([]string{"/linksub"})
			if err != nil {
				t.Fatalf("ResolveProjectRoot(/linksub) failed: %v", err)
			}
			if root != filepath.Clean("/ws") {
				t.Fatalf("ResolveProjectRoot(/linksub) = %q, want /ws", root)
			}

			// Symlinked explicit file /link_g.dml -> /ws/sub/gen/g.dml is force-excluded.
			filesFile, err := finder.Collect([]string{"/link_g.dml"})
			if err != nil {
				t.Fatalf("Collect(/link_g.dml) failed: %v", err)
			}
			if len(filesFile) != 0 {
				t.Fatalf(
					"expected /link_g.dml to be force-excluded, got %v",
					filesFile,
				)
			}

			// Broken symlink under symlinked parent resolves parent to /ws.
			m.setSymlink("/linkws/broken.dml", "/ws/missing.dml", 1, 1000, now)
			if !finder.IsForceExcludedPath("/linkws/broken.dml") {
				t.Error("expected /linkws/broken.dml to be force-excluded")
			}
		},
	)
}
