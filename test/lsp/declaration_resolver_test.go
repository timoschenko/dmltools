// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/lsp"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

func TestDeclaration_LSPIntegration(t *testing.T) {
	h := setupLSPHarness(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := h.client.Initialize(ctx, &protocol.InitializeParams{
		ClientInfo: protocol.ClientInfo{Name: "decl-test"},
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File("/ws"), Name: "ws"},
		}),
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if res.Capabilities.DeclarationProvider == nil {
		t.Fatal("expected DeclarationProvider capability to be advertised")
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}

	docURI := uri.File("/ws/main.dml")
	content := `dml 1.4;
device dev;

template root_t {
	shared method act();
	param width : uint32;
}

template mid_t is root_t {
	method act() default {}
	param width default 32;
}

bank b is mid_t {
	method act() {}
	param width = 64;
}

method caller() {
	b.act();
	b.width;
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

	// `b.act()` -> jumps to root_t `shared method act();` (line 4)
	declAct, err := h.client.Declaration(ctx, &protocol.DeclarationParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
		Position:     protocol.Position{Line: 19, Character: 4},
	})
	if err != nil {
		t.Fatalf("Declaration failed: %v", err)
	}
	locs, ok := declAct.(protocol.LocationSlice)
	if !ok || len(locs) == 0 || locs[0].Range.Start.Line != 4 {
		t.Fatalf("expected root_t act() on line 4, got %+v", declAct)
	}

	// `b.width` -> jumps to root_t `param width : uint32;` (line 5)
	declWidth, err := h.client.Declaration(ctx, &protocol.DeclarationParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
		Position:     protocol.Position{Line: 20, Character: 4},
	})
	if err != nil {
		t.Fatalf("Declaration failed: %v", err)
	}
	locsW, ok := declWidth.(protocol.LocationSlice)
	if !ok || len(locsW) == 0 || locsW[0].Range.Start.Line != 5 {
		t.Fatalf("expected root_t param width on line 5, got %+v", declWidth)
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

func TestResolveDeclaration_OverridesForwardsAndFallback(t *testing.T) {
	cache := lsp.NewFsCache()
	baseURI := "file:///ws/base.dml"
	mainURI := "file:///ws/main.dml"

	_ = cache.Open(baseURI, 1, `dml 1.4;
extern typedef struct hw_ctx hw_ctx_t;

template def_only_t {
	method on_event() default {}
	param mode default 1;
}
`)
	_ = cache.Open(mainURI, 1, `dml 1.4;
device dev;
import "base.dml";

typedef struct hw_ctx {
	uint32 val;
} hw_ctx_def_t;

constant STANDALONE = 10;

bank b is def_only_t {
	method on_event() {
		local int v = STANDALONE;
		local struct hw_ctx c;
	}
	param mode = 2;
}
`)
	ctx := context.Background()

	cases := []struct {
		name     string
		pos      protocol.Position
		wantURI  string
		wantLine uint32
	}{
		// Override `method on_event()` jumps to `default` decl in base.dml
		{
			"method override -> default decl",
			protocol.Position{Line: 11, Character: 9},
			baseURI,
			4,
		},
		// Override `param mode = 2;` jumps to `default` param in base.dml
		{
			"param override -> default param",
			protocol.Position{Line: 15, Character: 8},
			baseURI,
			5,
		},
		// `struct hw_ctx` jumps to `extern typedef struct hw_ctx` in base.dml
		{
			"struct usage -> extern forward",
			protocol.Position{Line: 13, Character: 16},
			baseURI,
			1,
		},
		// Standalone constant with no separate declaration falls back to def
		{
			"fallback to definition",
			protocol.Position{Line: 12, Character: 18},
			mainURI,
			8,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			locs, err := lsp.ResolveDeclaration(
				ctx,
				cache,
				mainURI,
				"/ws",
				tc.pos,
			)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(locs) == 0 || string(locs[0].URI) != tc.wantURI ||
				locs[0].Range.Start.Line != tc.wantLine {
				t.Fatalf(
					"expected %s:%d, got %+v",
					tc.wantURI,
					tc.wantLine,
					locs,
				)
			}
		})
	}

	// DML 1.2 returns nil cleanly.
	dml12URI := "file:///ws/legacy.dml"
	_ = cache.Open(dml12URI, 1, "dml 1.2;\ndevice legacy;\n")
	locs12, err := lsp.ResolveDeclaration(
		ctx,
		cache,
		dml12URI,
		"/ws",
		protocol.Position{Line: 1, Character: 8},
	)
	if err != nil || len(locs12) != 0 {
		t.Fatalf("expected nil for dml 1.2, got %+v (err=%v)", locs12, err)
	}
}

func TestResolveDeclaration_SameTemplateTypedAndDefaultParam(t *testing.T) {
	cache := lsp.NewFsCache()
	docURI := "file:///ws/same_tmpl_param.dml"
	_ = cache.Open(docURI, 1, `dml 1.4;
device dev;

template t {
	param x : uint32;
	param x default 5;
}

bank b is t {
	param x = 9;
}

method use_it() {
	b.x;
}
`)
	ctx := context.Background()
	for _, pos := range []protocol.Position{
		{Line: 9, Character: 7},
		{Line: 13, Character: 3},
	} {
		locs, err := lsp.ResolveDeclaration(ctx, cache, docURI, "/ws", pos)
		if err != nil {
			t.Fatalf("pos %+v: unexpected error: %v", pos, err)
		}
		if len(locs) != 1 || locs[0].Range.Start.Line != 4 {
			t.Fatalf(
				"pos %+v: expected abstract param on line 4, got %+v",
				pos,
				locs,
			)
		}
	}
}

func TestResolveDeclaration_SameContainerAbstractAndPrecedence(t *testing.T) {
	cache := lsp.NewFsCache()
	docURI := "file:///ws/same_container.dml"
	_ = cache.Open(docURI, 1, `dml 1.4;
device dev;

template base_t {
	param y : uint32;
}

template sub_t is base_t {
	param x : uint32;
	param x default 5;
	param y : uint32;
	param y default 7;
	method f() {
		x;
		y;
	}
}
`)
	ctx := context.Background()
	cases := []struct {
		name     string
		pos      protocol.Position
		wantLine uint32
	}{
		{
			"same-template param default -> abstract",
			protocol.Position{Line: 9, Character: 8},
			8,
		},
		{
			"same-template param usage -> abstract",
			protocol.Position{Line: 13, Character: 2},
			8,
		},
		{
			"base-template abstract beats same-template abstract (decl)",
			protocol.Position{Line: 11, Character: 8},
			4,
		},
		{
			"base-template abstract beats same-template abstract (usage)",
			protocol.Position{Line: 14, Character: 2},
			4,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			locs, err := lsp.ResolveDeclaration(
				ctx,
				cache,
				docURI,
				"/ws",
				tc.pos,
			)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(locs) != 1 || locs[0].Range.Start.Line != tc.wantLine {
				t.Fatalf(
					"expected line %d, got %+v",
					tc.wantLine,
					locs,
				)
			}
		})
	}
}

func TestDeclaration_DiamondTemplateDAG(t *testing.T) {
	cache := lsp.NewFsCache()
	docURI := "file:///ws/dag.dml"
	_ = cache.Open(docURI, 1, `dml 1.4;
device dev;

template root_t {
	shared method act();
}
template mid_t is root_t {
	shared method act();
}
bank b1 is (root_t, mid_t) {
	method act() {}
}
bank b2 is (mid_t, root_t) {
	method act() {}
}
`)
	ctx := context.Background()
	for _, tc := range []struct {
		name string
		pos  protocol.Position
	}{
		{"root_t listed first", protocol.Position{Line: 10, Character: 9}},
		{"mid_t listed first", protocol.Position{Line: 13, Character: 9}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			locs, err := lsp.ResolveDeclaration(
				ctx,
				cache,
				docURI,
				"/ws",
				tc.pos,
			)
			if err != nil || len(locs) != 1 || locs[0].Range.Start.Line != 4 {
				t.Fatalf(
					"expected root_t at line 4, got %+v (err=%v)",
					locs,
					err,
				)
			}
		})
	}
}
