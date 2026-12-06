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

func TestReferences_LSPIntegration(t *testing.T) {
	h := setupLSPHarness(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := h.client.Initialize(ctx, &protocol.InitializeParams{
		ClientInfo: protocol.ClientInfo{Name: "refs-test"},
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if res.Capabilities.ReferencesProvider == nil {
		t.Fatal("expected ReferencesProvider capability")
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}

	docURI := uri.File("/ws/refs.dml")
	content := `dml 1.4;
device dev;

method compute(int x) -> (int) {
	local int acc = x + 1;
	{
		local int acc = 99;
		acc;
	}
	return acc + x;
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

	// Outer `acc` with includeDeclaration: true -> lines 4 & 9 (not inner block!)
	withDecl, err := h.client.References(ctx, &protocol.ReferenceParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
		Position:     protocol.Position{Line: 9, Character: 9},
		Context:      protocol.ReferenceContext{IncludeDeclaration: true},
	})
	if err != nil {
		t.Fatalf("References failed: %v", err)
	}
	if len(withDecl) != 2 || withDecl[0].Range.Start.Line != 4 ||
		withDecl[1].Range.Start.Line != 9 {
		t.Fatalf("expected outer acc on lines 4 & 9, got %+v", withDecl)
	}

	// Outer `acc` with includeDeclaration: false -> line 9 only
	noDecl, err := h.client.References(ctx, &protocol.ReferenceParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
		Position:     protocol.Position{Line: 4, Character: 12},
		Context:      protocol.ReferenceContext{IncludeDeclaration: false},
	})
	if err != nil {
		t.Fatalf("References failed: %v", err)
	}
	if len(noDecl) != 1 || noDecl[0].Range.Start.Line != 9 {
		t.Fatalf("expected outer acc use on line 9 only, got %+v", noDecl)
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

func TestFindReferences_TemplateFamiliesCrossFileAndIsolation(t *testing.T) {
	tmpDir := t.TempDir()
	writeTestFile(t, filepath.Join(tmpDir, ".gitignore"), "ignored.dml\n")

	defsPath := filepath.Join(tmpDir, "defs.dml")
	devPath := filepath.Join(tmpDir, "dev.dml")
	implPath := filepath.Join(tmpDir, "impl.dml")
	otherPath := filepath.Join(tmpDir, "other.dml")
	ignoredPath := filepath.Join(tmpDir, "ignored.dml")

	writeTestFile(t, defsPath, `dml 1.4;
typedef struct info {
	uint32 code;
} info_t;

template handler_t {
	shared method handle();
	param tag : uint32;
}
`)

	writeTestFile(t, devPath, `dml 1.4;
device dev1;
import "defs.dml";
import "impl.dml";

/* 🔥🔥 */ method call_it(info_t *p) {
	local info_t v = { .code = 3 };
	/* 🔥🔥 */ v.code = p->code;
	b.handle();
	b.tag;
}
`)

	writeTestFile(t, implPath, `dml 1.4;
bank b is handler_t {
	method handle() {
		default();
	}
	param tag = 10;
	method helper() {
		this.handle();
	}
}
`)

	// Separate unrelated device with identical names must stay isolated.
	writeTestFile(t, otherPath, `dml 1.4;
device dev2;
template handler_t {
	shared method handle();
}
bank b is handler_t {
	method handle() {}
}
method m() { b.handle(); }
`)

	writeTestFile(t, ignoredPath, `dml 1.4;
device ig;
import "defs.dml";
bank b_ig is handler_t {
	method handle() {}
}
`)

	cache := lsp.NewFsCache()
	ctx := context.Background()
	defsURI := string(uri.File(defsPath))
	devURI := string(uri.File(devPath))
	implURI := string(uri.File(implPath))

	// 1. Template member family `handle()` (with includeDeclaration: true):
	//    - defs.dml line 6 (`shared method handle();`)
	//    - impl.dml line 2 (`method handle()`)
	//    - impl.dml line 3 (`default();`)
	//    - impl.dml line 7 (`this.handle();`)
	//    - dev.dml line 8 (`b.handle();`)
	locsHandle, err := lsp.FindReferences(
		ctx,
		cache,
		implURI,
		tmpDir,
		protocol.Position{Line: 2, Character: 9},
		true,
	)
	if err != nil {
		t.Fatalf("FindReferences handle error: %v", err)
	}
	if len(locsHandle) != 5 {
		t.Fatalf(
			"expected 5 handle refs, got %d (%+v)",
			len(locsHandle),
			locsHandle,
		)
	}

	// Same query with includeDeclaration: false -> 3 uses (`b.handle()`, `default()`, `this.handle()`)
	locsHandleNoDecl, err := lsp.FindReferences(
		ctx,
		cache,
		defsURI,
		tmpDir,
		protocol.Position{Line: 6, Character: 16},
		false,
	)
	if err != nil {
		t.Fatalf("FindReferences handle noDecl error: %v", err)
	}
	if len(locsHandleNoDecl) != 3 {
		t.Fatalf(
			"expected 3 handle uses, got %d (%+v)",
			len(locsHandleNoDecl),
			locsHandleNoDecl,
		)
	}

	// 2. Template `handler_t` references (includeDeclaration: false) -> impl.dml line 1
	locsTmpl, err := lsp.FindReferences(
		ctx,
		cache,
		defsURI,
		tmpDir,
		protocol.Position{Line: 5, Character: 11},
		false,
	)
	if err != nil {
		t.Fatalf("FindReferences template error: %v", err)
	}
	if len(locsTmpl) != 1 || string(locsTmpl[0].URI) != implURI ||
		locsTmpl[0].Range.Start.Line != 1 {
		t.Fatalf("expected only impl.dml:1, got %+v", locsTmpl)
	}

	// 3. Struct field `code` (with UTF-16 emoji line in dev.dml):
	//    - defs.dml line 2 (decl)
	//    - dev.dml line 6 (`.code = 3`)
	//    - dev.dml line 7 (`v.code` and `p->code`)
	locsCode, err := lsp.FindReferences(
		ctx,
		cache,
		devURI,
		tmpDir,
		protocol.Position{Line: 7, Character: 16},
		true,
	)
	if err != nil {
		t.Fatalf("FindReferences struct field error: %v", err)
	}
	if len(locsCode) != 4 {
		t.Fatalf("expected 4 code refs, got %d (%+v)", len(locsCode), locsCode)
	}

	// 4. Import references for `defs.dml` from dev.dml line 2 -> dev.dml:2
	//    (ignored.dml is excluded by .gitignore)
	locsImp, err := lsp.FindReferences(
		ctx,
		cache,
		devURI,
		tmpDir,
		protocol.Position{Line: 2, Character: 8},
		true,
	)
	if err != nil {
		t.Fatalf("FindReferences import error: %v", err)
	}
	if len(locsImp) != 1 || string(locsImp[0].URI) != devURI ||
		locsImp[0].Range.Start.Line != 2 {
		t.Fatalf("expected 1 import ref at dev.dml:2, got %+v", locsImp)
	}

	// 5. Cancelled context returns context.Canceled cleanly.
	cancelledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := lsp.FindReferences(
		cancelledCtx,
		cache,
		defsURI,
		tmpDir,
		protocol.Position{Line: 5, Character: 11},
		true,
	); err == nil {
		t.Fatal("expected error for cancelled context")
	}
}

func TestFindReferences_SignatureParamsInEachDefaultAndCone(t *testing.T) {
	tmpDir := t.TempDir()
	tmplPath := filepath.Join(tmpDir, "tmpl.dml")
	devPath := filepath.Join(tmpDir, "dev.dml")

	writeTestFile(t, tmplPath, `dml 1.4;
template t {
	param x : uint32;
	param x default 5;
	shared method m();
	shared method act(int x);
	method helper() {
		this.m();
	}
}
template t_def {
	method m() default {}
}
`)

	writeTestFile(t, devPath, `dml 1.4;
device dev;
import "tmpl.dml";

extern void ext_fn(int x);
typedef void (*cb_t)(int x);
hook(int x) ev_h;

bank b1 is (t, t_def) {
	in each register {
		shared method on_tick();
	}
	param x = 9;
	method m() {
		this.default();
	}
	method act(int y) {
		this.x;
	}
	register r1 size 4 {
		method on_tick() {}
	}
}

bank b2 {
	register r2 size 4 {
		method on_tick() {}
	}
}

method run() {
	b1.m();
	b1.r1.on_tick();
	b2.r2.on_tick();
}
`)

	cache := lsp.NewFsCache()
	ctx := context.Background()
	tmplURI := string(uri.File(tmplPath))
	devURI := string(uri.File(devPath))

	// 1. `this.x` on line 17: includes both tmpl.dml param decls (2, 3),
	//    dev.dml param x = 9 (12), and this.x (17), without false positives from
	//    shared method act(int x), ext_fn(int x), cb_t(int x), or hook(int x).
	xRefs, err := lsp.FindReferences(
		ctx,
		cache,
		devURI,
		tmpDir,
		protocol.Position{Line: 17, Character: 8},
		true,
	)
	if err != nil {
		t.Fatalf("FindReferences x error: %v", err)
	}
	if len(xRefs) != 4 {
		t.Fatalf("expected 4 x refs, got %d (%+v)", len(xRefs), xRefs)
	}

	// 2. `b1.m()` from dev.dml line 31: includes dev.dml:13 (override),
	//    dev.dml:14 (this.default()), dev.dml:31 (call), tmpl.dml:4 (shared),
	//    tmpl.dml:7 (this.m() inside imported tmpl.dml), and tmpl.dml:11 (default).
	mRefs, err := lsp.FindReferences(
		ctx,
		cache,
		devURI,
		tmpDir,
		protocol.Position{Line: 31, Character: 4},
		true,
	)
	if err != nil {
		t.Fatalf("FindReferences m error: %v", err)
	}
	if len(mRefs) != 6 {
		t.Fatalf("expected 6 m refs, got %d (%+v)", len(mRefs), mRefs)
	}

	// Symmetric multi-template family: starting on t.m in tmpl.dml finds the
	// same 6 refs (including t_def.m and b1.m's this.default()).
	tmplMRefs, err := lsp.FindReferences(
		ctx,
		cache,
		tmplURI,
		tmpDir,
		protocol.Position{Line: 4, Character: 15},
		true,
	)
	if err != nil || len(tmplMRefs) != 6 {
		t.Fatalf(
			"expected 6 refs starting from t.m, got %d (%+v, err=%v)",
			len(tmplMRefs),
			tmplMRefs,
			err,
		)
	}
	sawTmplHelper := false
	sawThisDefault := false
	for _, loc := range mRefs {
		if string(loc.URI) == tmplURI && loc.Range.Start.Line == 7 {
			sawTmplHelper = true
		}
		if string(loc.URI) == devURI && loc.Range.Start.Line == 14 {
			sawThisDefault = true
		}
	}
	if !sawTmplHelper || !sawThisDefault {
		t.Fatalf(
			"expected tmpl helper (saw=%v) and this.default() (saw=%v) in %+v",
			sawTmplHelper,
			sawThisDefault,
			mRefs,
		)
	}

	// 3. Bank-scoped `in each register { shared method on_tick(); }`:
	//    matches b1's in each (10), b1.r1.on_tick (20), and b1.r1.on_tick() (32),
	//    ignoring b2.r2.on_tick (26, 33).
	tickRefs, err := lsp.FindReferences(
		ctx,
		cache,
		devURI,
		tmpDir,
		protocol.Position{Line: 10, Character: 17},
		true,
	)
	if err != nil {
		t.Fatalf("FindReferences on_tick error: %v", err)
	}
	if len(tickRefs) != 3 {
		t.Fatalf(
			"expected 3 on_tick refs, got %d (%+v)",
			len(tickRefs),
			tickRefs,
		)
	}
}

func TestFindReferences_DeviceImportsAndTopLevelThis(t *testing.T) {
	tmpDir := t.TempDir()
	basePath := filepath.Join(tmpDir, "base.dml")
	mainPath := filepath.Join(tmpDir, "main.dml")

	writeTestFile(t, basePath, `dml 1.4;
extern typedef struct hw_ctx hw_ctx_t;
method helper(hw_ctx_t *p) -> (int) {
	return DEV_C;
}
`)
	writeTestFile(t, mainPath, `dml 1.4;
device my_dev;
import "base.dml";

typedef struct hw_ctx {
	uint32 val;
} hw_ctx_def_t;

constant DEV_C = 1;

method top_m() {
	this;
	local int x = DEV_C;
}
`)

	cache := lsp.NewFsCache()
	ctx := context.Background()
	baseURI := string(uri.File(basePath))
	mainURI := string(uri.File(mainPath))

	// 1. struct hw_ctx in device file finds extern typedef struct in base.dml.
	hwRefs, err := lsp.FindReferences(
		ctx,
		cache,
		mainURI,
		tmpDir,
		protocol.Position{Line: 4, Character: 16},
		true,
	)
	if err != nil || len(hwRefs) != 2 {
		t.Fatalf("expected 2 hw_ctx refs, got %+v (err=%v)", hwRefs, err)
	}
	if string(hwRefs[0].URI) != baseURI || hwRefs[0].Range.Start.Line != 1 {
		t.Fatalf("expected base.dml:1 extern struct ref, got %+v", hwRefs)
	}

	// 2. DEV_C in device file finds reference in imported base.dml.
	constRefs, err := lsp.FindReferences(
		ctx,
		cache,
		mainURI,
		tmpDir,
		protocol.Position{Line: 8, Character: 10},
		true,
	)
	if err != nil || len(constRefs) != 3 {
		t.Fatalf("expected 3 DEV_C refs, got %+v (err=%v)", constRefs, err)
	}
	if string(constRefs[0].URI) != baseURI ||
		constRefs[0].Range.Start.Line != 3 {
		t.Fatalf("expected base.dml:3 ref, got %+v", constRefs)
	}

	// 3. Top-level `this` resolves to device my_dev.
	thisRefs, err := lsp.FindReferences(
		ctx,
		cache,
		mainURI,
		tmpDir,
		protocol.Position{Line: 11, Character: 2},
		true,
	)
	if err != nil || len(thisRefs) != 1 ||
		thisRefs[0].Range.Start.Line != 1 {
		t.Fatalf(
			"expected device decl (line 1), got %+v (err=%v)",
			thisRefs,
			err,
		)
	}

	// 4. Synthetic `this` in standalone file without device decl returns nil.
	noDevURI := string(uri.File(filepath.Join(tmpDir, "nodev.dml")))
	_ = cache.Open(noDevURI, 1, `dml 1.4;
method m() { this; }
`)
	noDevRefs, err := lsp.FindReferences(
		ctx,
		cache,
		noDevURI,
		tmpDir,
		protocol.Position{Line: 1, Character: 14},
		true,
	)
	if err != nil || noDevRefs != nil {
		t.Fatalf(
			"expected nil refs for synthetic this, got %+v (err=%v)",
			noDevRefs,
			err,
		)
	}
}

func TestFindReferences_PreprocIfNestedRuntimeBlocks(t *testing.T) {
	cache := lsp.NewFsCache()
	docURI := "file:///ws/preproc_blocks.dml"
	_ = cache.Open(docURI, 1, `dml 1.4;
device dev;

method m(bool a, bool b) {
	#if (true) {
		if (a) {
			local int x = 1;
			x;
		}
		if (b) {
			local int x = 2;
			x;
		}
	}
}
`)
	refs, err := lsp.FindReferences(
		context.Background(),
		cache,
		docURI,
		"/ws",
		protocol.Position{Line: 7, Character: 3},
		true,
	)
	if err != nil || len(refs) != 2 {
		t.Fatalf(
			"expected 2 isolated refs for first block x, got %+v (err=%v)",
			refs,
			err,
		)
	}
}
