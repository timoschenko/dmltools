// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/lsp"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

func TestImplementation_LSPIntegration(t *testing.T) {
	h := setupLSPHarness(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := h.client.Initialize(ctx, &protocol.InitializeParams{
		ClientInfo: protocol.ClientInfo{Name: "impl-test"},
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if res.Capabilities.ImplementationProvider == nil {
		t.Fatal("expected ImplementationProvider capability")
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}

	docURI := uri.File("/ws/impl.dml")
	content := `dml 1.4;
device dev;

template base_t {
	shared method run();
	param p : uint32;
}

template sub_t is base_t {
	method run() default {}
}

bank b {
	register r1 size 4 is sub_t {
		method run() {}
		param p = 1;
	}
	in each base_t {
		param p default 0;
	}
}
`
	if err := h.client.DidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:        docURI,
			LanguageID: "dml",
			Version:    1,
			Text:       content,
		},
	}); err != nil {
		t.Fatalf("DidOpen failed: %v", err)
	}
	waitFor(t, 2*time.Second, func() bool {
		return h.server.FsCache().HasOverlay(string(docURI))
	})

	// 1. Implementation on `template base_t` (line 3) -> sub_t (line 8), r1 (line 13), `in each base_t` (line 17)
	implTmpl, err := h.client.Implementation(
		ctx,
		&protocol.ImplementationParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
			Position:     protocol.Position{Line: 3, Character: 10},
		},
	)
	if err != nil {
		t.Fatalf("Implementation failed: %v", err)
	}
	locs, ok := implTmpl.(protocol.LocationSlice)
	if !ok || len(locs) != 3 {
		t.Fatalf("expected 3 template implementations, got %+v", implTmpl)
	}
	if locs[0].Range.Start.Line != 8 || locs[1].Range.Start.Line != 13 ||
		locs[2].Range.Start.Line != 17 {
		t.Fatalf("unexpected template implementation lines: %+v", locs)
	}

	// 2. Implementation on `shared method run()` (line 4) -> sub_t.run (line 9) and r1.run (line 14)
	implMethod, err := h.client.Implementation(
		ctx,
		&protocol.ImplementationParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
			Position:     protocol.Position{Line: 4, Character: 16},
		},
	)
	if err != nil {
		t.Fatalf("Implementation failed: %v", err)
	}
	mLocs, ok := implMethod.(protocol.LocationSlice)
	if !ok || len(mLocs) != 2 || mLocs[0].Range.Start.Line != 9 ||
		mLocs[1].Range.Start.Line != 14 {
		t.Fatalf("expected run overrides on lines 9 & 14, got %+v", implMethod)
	}

	// 3. Implementation on `param p : uint32;` (line 5) -> r1.p (line 15) and in-each p (line 18)
	implParam, err := h.client.Implementation(
		ctx,
		&protocol.ImplementationParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
			Position:     protocol.Position{Line: 5, Character: 8},
		},
	)
	if err != nil {
		t.Fatalf("Implementation failed: %v", err)
	}
	pLocs, ok := implParam.(protocol.LocationSlice)
	if !ok || len(pLocs) != 2 || pLocs[0].Range.Start.Line != 15 ||
		pLocs[1].Range.Start.Line != 18 {
		t.Fatalf(
			"expected param overrides on lines 15 & 18, got %+v",
			implParam,
		)
	}

	_ = h.client.Shutdown(ctx)
	_ = h.client.Exit(ctx)
	select {
	case err := <-h.done:
		if err != nil && !errors.Is(err, io.EOF) {
			t.Logf("server exit: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("server did not terminate")
	}
}

func TestResolveImplementation_WorkspaceGitignoreOverlayAndInterfaces(
	t *testing.T,
) {
	tmpDir := t.TempDir()
	writeTestFile(t, filepath.Join(tmpDir, ".gitignore"), "ignored.dml\n")

	defsPath := filepath.Join(tmpDir, "defs.dml")
	dev1Path := filepath.Join(tmpDir, "dev1.dml")
	ignoredPath := filepath.Join(tmpDir, "ignored.dml")
	otherDevPath := filepath.Join(tmpDir, "other_dev.dml")

	writeTestFile(t, defsPath, `dml 1.4;
template irq_source {
	shared method raise();
}
`)
	writeTestFile(t, dev1Path, `dml 1.4;
device dev1;
import "defs.dml";

connect sig {
	interface signal;
}

port p {
	implement signal {
		method signal_raise() {}
	}
}

bank b {
	is irq_source;
	method raise() {}
}
`)
	writeTestFile(t, ignoredPath, `dml 1.4;
device ignored_dev;
import "defs.dml";
bank ig is irq_source {
	method raise() {}
}
`)
	writeTestFile(t, otherDevPath, `dml 1.4;
device dev2;
template irq_source {
	shared method raise();
}
bank b2 is irq_source {
	method raise() {}
}
`)

	cache := lsp.NewFsCache()
	ctx := context.Background()
	defsURI := string(uri.File(defsPath))
	dev1URI := string(uri.File(dev1Path))

	// 1. Template `irq_source` in defs.dml -> dev1.b only (ignores gitignored
	// file and unrelated dev2's shadowed irq_source).
	locs, err := lsp.ResolveImplementation(
		ctx,
		cache,
		defsURI,
		tmpDir,
		protocol.Position{Line: 1, Character: 11},
	)
	if err != nil {
		t.Fatalf("ResolveImplementation error: %v", err)
	}
	if len(locs) != 1 || string(locs[0].URI) != dev1URI ||
		locs[0].Range.Start.Line != 14 {
		t.Fatalf("expected only dev1.dml:14, got %+v", locs)
	}

	// 2. Interface `signal` on line 5 of dev1.dml -> `implement signal` line 9
	ifaceLocs, err := lsp.ResolveImplementation(
		ctx,
		cache,
		dev1URI,
		tmpDir,
		protocol.Position{Line: 5, Character: 12},
	)
	if err != nil {
		t.Fatalf("ResolveImplementation interface error: %v", err)
	}
	if len(ifaceLocs) != 1 || string(ifaceLocs[0].URI) != dev1URI ||
		ifaceLocs[0].Range.Start.Line != 9 {
		t.Fatalf("expected implement signal at line 9, got %+v", ifaceLocs)
	}

	// 3. Unsaved overlay edit adding a second implementer on dev1.dml
	_ = cache.Open(dev1URI, 1, `dml 1.4;
device dev1;
import "defs.dml";

connect sig {
	interface signal;
}

port p {
	implement signal {
		method signal_raise() {}
	}
}

bank b {
	is irq_source;
	method raise() {}
}

bank b_unsaved is irq_source {
	method raise() {}
}
`)
	overlayLocs, err := lsp.ResolveImplementation(
		ctx,
		cache,
		defsURI,
		tmpDir,
		protocol.Position{Line: 2, Character: 16},
	)
	if err != nil {
		t.Fatalf("ResolveImplementation overlay error: %v", err)
	}
	if len(overlayLocs) != 2 || overlayLocs[0].Range.Start.Line != 16 ||
		overlayLocs[1].Range.Start.Line != 20 {
		t.Fatalf(
			"expected 2 raise() overrides (lines 16, 20), got %+v",
			overlayLocs,
		)
	}
}

func TestResolveImplementation_DownwardShadowingAndInEach(t *testing.T) {
	tmpDir := t.TempDir()
	defsPath := filepath.Join(tmpDir, "defs.dml")
	dev1Path := filepath.Join(tmpDir, "dev1.dml")
	otherPath := filepath.Join(tmpDir, "other.dml")

	writeTestFile(t, defsPath, `dml 1.4;
template base_t {
	shared method act();
}
template mid_t is base_t {
	method act() default {}
}
`)

	writeTestFile(t, dev1Path, `dml 1.4;
device dev1;
import "defs.dml";

in each register {
	shared method on_reset();
}

bank b1 is mid_t {
	in each register {
		shared method on_tick();
	}
	method act() {}
	register r1 size 4 {
		method on_tick() {}
		method on_reset() {}
	}
}

bank b2 is base_t {
	method act() {}
	register r2 size 4 {
		method on_tick() {}
	}
}
`)

	writeTestFile(t, otherPath, `dml 1.4;
device dev2;
import "defs.dml";

template mid_t {}
template sub_shadow is mid_t {
	method act() {}
}
in each mid_t {
	param p = 1;
}
`)

	cache := lsp.NewFsCache()
	ctx := context.Background()
	defsURI := string(uri.File(defsPath))
	dev1URI := string(uri.File(dev1Path))

	// 1. base_t: excludes shadowed sub_shadow / in each mid_t from other.dml.
	baseImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		defsURI,
		tmpDir,
		protocol.Position{Line: 1, Character: 10},
	)
	if err != nil {
		t.Fatalf("ResolveImplementation base_t error: %v", err)
	}
	if len(baseImpls) != 3 {
		t.Fatalf("expected 3 base_t impls, got %+v", baseImpls)
	}
	for _, loc := range baseImpls {
		if string(loc.URI) == string(uri.File(otherPath)) {
			t.Fatalf("shadowed other.dml leaked into impls: %+v", baseImpls)
		}
	}

	// 2. Downward member sub-hierarchy:
	//    base_t.act -> [mid_t.act, b1.act, b2.act]
	baseActImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		defsURI,
		tmpDir,
		protocol.Position{Line: 2, Character: 16},
	)
	if err != nil || len(baseActImpls) != 3 {
		t.Fatalf(
			"expected 3 base_t.act impls, got %+v (err=%v)",
			baseActImpls,
			err,
		)
	}

	//    mid_t.act -> [b1.act]
	midActImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		defsURI,
		tmpDir,
		protocol.Position{Line: 5, Character: 9},
	)
	if err != nil || len(midActImpls) != 1 ||
		string(midActImpls[0].URI) != dev1URI ||
		midActImpls[0].Range.Start.Line != 12 {
		t.Fatalf(
			"expected only b1.act (line 12), got %+v (err=%v)",
			midActImpls,
			err,
		)
	}

	//    concrete b1.act -> nil
	leafActImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		dev1URI,
		tmpDir,
		protocol.Position{Line: 12, Character: 9},
	)
	if err != nil || len(leafActImpls) != 0 {
		t.Fatalf(
			"expected nil for concrete leaf override, got %+v (err=%v)",
			leafActImpls,
			err,
		)
	}

	// 3. Bank-scoped `in each register { shared method on_tick(); }` -> b1.r1 only.
	tickImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		dev1URI,
		tmpDir,
		protocol.Position{Line: 10, Character: 17},
	)
	if err != nil || len(tickImpls) != 1 ||
		tickImpls[0].Range.Start.Line != 14 {
		t.Fatalf(
			"expected only b1.r1.on_tick (line 14), got %+v (err=%v)",
			tickImpls,
			err,
		)
	}

	// 4. File-level `in each register { shared method on_reset(); }` -> b1.r1.
	resetImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		dev1URI,
		tmpDir,
		protocol.Position{Line: 5, Character: 16},
	)
	if err != nil || len(resetImpls) != 1 ||
		resetImpls[0].Range.Start.Line != 15 {
		t.Fatalf(
			"expected only b1.r1.on_reset (line 15), got %+v (err=%v)",
			resetImpls,
			err,
		)
	}
}

func TestResolveImplementation_DeviceImportsCrossUnitAndNestedInEach(
	t *testing.T,
) {
	tmpDir := t.TempDir()

	// 1. Template & interface in device file implemented in imported file.
	devPath := filepath.Join(tmpDir, "dev.dml")
	implPath := filepath.Join(tmpDir, "impl.dml")
	writeTestFile(t, devPath, `dml 1.4;
device my_dev;
import "impl.dml";
template my_t { shared method act(); }
connect c { interface sig; }
`)
	writeTestFile(t, implPath, `dml 1.4;
bank b is my_t { method act() {} }
port p { implement sig { method raise() {} } }
`)

	cache := lsp.NewFsCache()
	ctx := context.Background()
	devURI := string(uri.File(devPath))
	implURI := string(uri.File(implPath))

	tmplImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		devURI,
		tmpDir,
		protocol.Position{Line: 3, Character: 10},
	)
	if err != nil || len(tmplImpls) != 1 ||
		string(tmplImpls[0].URI) != implURI ||
		tmplImpls[0].Range.Start.Line != 1 {
		t.Fatalf("expected impl.dml:1 for my_t, got %+v (err=%v)",
			tmplImpls, err)
	}

	ifaceImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		devURI,
		tmpDir,
		protocol.Position{Line: 4, Character: 22},
	)
	if err != nil || len(ifaceImpls) != 1 ||
		string(ifaceImpls[0].URI) != implURI ||
		ifaceImpls[0].Range.Start.Line != 2 {
		t.Fatalf("expected impl.dml:2 for sig, got %+v (err=%v)",
			ifaceImpls, err)
	}

	// 2. Cross-unit lookupTemplate isolation: rootFile's helper_t must not
	// shadow dev2's sibling helper_t.
	subDir := filepath.Join(tmpDir, "isolation")
	sharedPath := filepath.Join(subDir, "shared.dml")
	dev1Path := filepath.Join(subDir, "dev1.dml")
	dev2MainPath := filepath.Join(subDir, "dev2_main.dml")
	dev2DefsPath := filepath.Join(subDir, "dev2_defs.dml")
	dev2ImplPath := filepath.Join(subDir, "dev2_impl.dml")

	writeTestFile(t, sharedPath, `dml 1.4;
template target_t { shared method run(); }
`)
	writeTestFile(t, dev1Path, `dml 1.4;
device dev1;
import "shared.dml";
template helper_t {}
bank b1 is target_t {}
`)
	writeTestFile(t, dev2MainPath, `dml 1.4;
device dev2;
import "shared.dml";
import "dev2_defs.dml";
import "dev2_impl.dml";
`)
	writeTestFile(t, dev2DefsPath, `dml 1.4;
template helper_t is target_t {}
`)
	writeTestFile(t, dev2ImplPath, `dml 1.4;
bank b2 is helper_t { method run() {} }
`)

	dev1URI := string(uri.File(dev1Path))
	dev2ImplURI := string(uri.File(dev2ImplPath))
	crossImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		dev1URI,
		subDir,
		protocol.Position{Line: 4, Character: 12},
	)
	if err != nil {
		t.Fatalf("cross-unit ResolveImplementation error: %v", err)
	}
	sawB2 := false
	for _, loc := range crossImpls {
		if string(loc.URI) == dev2ImplURI && loc.Range.Start.Line == 1 {
			sawB2 = true
		}
	}
	if !sawB2 {
		t.Fatalf("expected b2 in %s:1, got %+v", dev2ImplURI, crossImpls)
	}

	// 3. Nested & indirect `in each` member implementations.
	inEachURI := string(uri.File(filepath.Join(tmpDir, "nested_ineach.dml")))
	_ = cache.Open(inEachURI, 1, `dml 1.4;
device dev;
template reg_holder {
	in each register {
		shared method on_tick();
	}
}
in each bank {
	is reg_holder;
	in each register {
		shared method on_tock();
	}
}
bank b {
	register r size 4 {
		method on_tick() {}
		method on_tock() {}
	}
}
`)
	tickImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		inEachURI,
		tmpDir,
		protocol.Position{Line: 4, Character: 17},
	)
	if err != nil || len(tickImpls) != 1 ||
		tickImpls[0].Range.Start.Line != 15 {
		t.Fatalf(
			"expected indirect in-each on_tick at line 15, got %+v (err=%v)",
			tickImpls,
			err,
		)
	}
	tockImpls, err := lsp.ResolveImplementation(
		ctx,
		cache,
		inEachURI,
		tmpDir,
		protocol.Position{Line: 10, Character: 17},
	)
	if err != nil || len(tockImpls) != 1 ||
		tockImpls[0].Range.Start.Line != 16 {
		t.Fatalf(
			"expected nested in-each on_tock at line 16, got %+v (err=%v)",
			tockImpls,
			err,
		)
	}
}
