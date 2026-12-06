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

func TestTypeDefinition_LSPIntegration(t *testing.T) {
	h := setupLSPHarness(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := h.client.Initialize(ctx, &protocol.InitializeParams{
		ClientInfo: protocol.ClientInfo{Name: "typedef-test"},
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if res.Capabilities.TypeDefinitionProvider == nil {
		t.Fatal("expected TypeDefinitionProvider capability")
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}

	docURI := uri.File("/ws/types.dml")
	content := `dml 1.4;
device dev;

typedef struct pkt {
	uint32 id;
} pkt_t;

template my_reg {
	param p = 1;
}

bank b {
	register r size 4 is my_reg;
}

method run(pkt_t *in_p) {
	local uint32 prim = 0;
	in_p;
	prim;
	b.r;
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

	// `in_p;` -> pkt_t (line 5)
	tdRes, err := h.client.TypeDefinition(ctx, &protocol.TypeDefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
		Position:     protocol.Position{Line: 17, Character: 2},
	})
	if err != nil {
		t.Fatalf("TypeDefinition failed: %v", err)
	}
	locs, ok := tdRes.(protocol.LocationSlice)
	if !ok || len(locs) == 0 || locs[0].Range.Start.Line != 5 {
		t.Fatalf("expected pkt_t on line 5, got %+v", tdRes)
	}

	// `prim;` -> nil (built-in uint32)
	tdPrim, err := h.client.TypeDefinition(
		ctx,
		&protocol.TypeDefinitionParams{
			TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
			Position:     protocol.Position{Line: 18, Character: 2},
		},
	)
	if err != nil {
		t.Fatalf("TypeDefinition failed: %v", err)
	}
	if tdPrim != nil {
		t.Fatalf("expected nil for built-in type, got %+v", tdPrim)
	}

	// `b.r;` -> template my_reg (line 7)
	tdObj, err := h.client.TypeDefinition(ctx, &protocol.TypeDefinitionParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
		Position:     protocol.Position{Line: 19, Character: 3},
	})
	if err != nil {
		t.Fatalf("TypeDefinition failed: %v", err)
	}
	locsObj, ok := tdObj.(protocol.LocationSlice)
	if !ok || len(locsObj) == 0 || locsObj[0].Range.Start.Line != 7 {
		t.Fatalf("expected my_reg on line 7, got %+v", tdObj)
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

func TestResolveTypeDefinition_DmlConstructsAndCrossFile(t *testing.T) {
	cache := lsp.NewFsCache()
	defsURI := "file:///ws/defs.dml"
	mainURI := "file:///ws/main.dml"

	_ = cache.Open(defsURI, 1, `dml 1.4;
typedef struct item {
	uint32 val;
} item_t;

typedef item_t item_alias_t;

template item_tmpl {
	param tag = 1;
}
`)
	_ = cache.Open(mainURI, 1, `dml 1.4;
device dev;
import "defs.dml";

template t1 {}
template t2 {}

typedef layout "le" {
	uint32 word;
} my_lay_t;

hook(item_t) ev_hook;

bank b is (t1, t2) {
	param typed_p : item_alias_t;
	session sequence(item_tmpl) seq_items;
	method run(item_alias_t arg) {
		local typeof(arg) inferred;
		local my_lay_t lay_var;
		after ev_hook -> (msg): consume(msg);
		foreach elem in (each item_tmpl in (dev)) {
			elem;
		}
		this;
		inferred;
		lay_var;
		seq_items;
		typed_p;
	}
}

method consume(item_t x) {}
`)

	ctx := context.Background()

	cases := []struct {
		name      string
		pos       protocol.Position
		wantURI   string
		wantLines []uint32
	}{
		// `arg` -> item_alias_t in defs.dml line 5
		{
			"param alias type",
			protocol.Position{Line: 16, Character: 26},
			defsURI,
			[]uint32{5},
		},
		// `inferred` (typeof(arg)) -> item_alias_t in defs.dml line 5
		{
			"typeof(arg) local",
			protocol.Position{Line: 24, Character: 3},
			defsURI,
			[]uint32{5},
		},
		// `lay_var` -> my_lay_t line 9
		{
			"layout typedef var",
			protocol.Position{Line: 25, Character: 3},
			mainURI,
			[]uint32{9},
		},
		// `seq_items` (sequence(item_tmpl)) -> item_tmpl in defs.dml line 7
		{
			"sequence(item_tmpl)",
			protocol.Position{Line: 26, Character: 3},
			defsURI,
			[]uint32{7},
		},
		// `typed_p` -> item_alias_t in defs.dml line 5
		{
			"typed param",
			protocol.Position{Line: 27, Character: 3},
			defsURI,
			[]uint32{5},
		},
		// `msg` in `after ev_hook -> (msg): consume(msg)` -> item_t (line 3)
		{
			"after hook arg",
			protocol.Position{Line: 19, Character: 34},
			defsURI,
			[]uint32{3},
		},
		// `elem` in `foreach elem in (each item_tmpl in (dev))` -> item_tmpl
		{
			"foreach each template var",
			protocol.Position{Line: 21, Character: 4},
			defsURI,
			[]uint32{7},
		},
		// `this;` inside `bank b is (t1, t2)` -> [t1 (line 4), t2 (line 5)]
		{
			"this object applied templates",
			protocol.Position{Line: 23, Character: 3},
			mainURI,
			[]uint32{4, 5},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			locs, err := lsp.ResolveTypeDefinition(
				ctx,
				cache,
				mainURI,
				"/ws",
				tc.pos,
			)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(locs) != len(tc.wantLines) {
				t.Fatalf(
					"expected %d locs, got %d (%+v)",
					len(tc.wantLines),
					len(locs),
					locs,
				)
			}
			for i, wantLine := range tc.wantLines {
				if string(locs[i].URI) != tc.wantURI ||
					locs[i].Range.Start.Line != wantLine {
					t.Fatalf(
						"loc[%d]: expected %s:%d, got %+v",
						i,
						tc.wantURI,
						wantLine,
						locs[i],
					)
				}
			}
		})
	}
}

func TestResolveTypeDefinition_SignatureParams(t *testing.T) {
	cache := lsp.NewFsCache()
	uri := "file:///ws/sig_types.dml"
	content := `dml 1.4;
device dev;

typedef struct pkt {
	uint32 id;
} pkt_t;

extern void ext_fn(pkt_t *x);
typedef void (*cb_t)(pkt_t *x);
hook(pkt_t *x) ev_h;

template t {
	shared method act(pkt_t *x);
}
`
	if err := cache.Open(uri, 1, content); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	ctx := context.Background()

	positions := []protocol.Position{
		{Line: 7, Character: 26},
		{Line: 8, Character: 28},
		{Line: 9, Character: 12},
		{Line: 12, Character: 26},
	}
	for _, pos := range positions {
		locs, err := lsp.ResolveTypeDefinition(ctx, cache, uri, "", pos)
		if err != nil {
			t.Fatalf("pos %+v: unexpected error: %v", pos, err)
		}
		if len(locs) != 1 || locs[0].Range.Start.Line != 5 {
			t.Fatalf("pos %+v: expected pkt_t on line 5, got %+v", pos, locs)
		}
	}
}

func TestResolveTypeDefinition_InheritedTypedParamsAndTopThis(t *testing.T) {
	cache := lsp.NewFsCache()
	defsURI := "file:///ws/defs.dml"
	mainURI := "file:///ws/main.dml"

	_ = cache.Open(defsURI, 1, `dml 1.4;
typedef struct cfg { uint32 val; } cfg_t;
template base_t {
	param cfg : cfg_t;
}
template dev_t {
	param dp = 1;
}
`)
	_ = cache.Open(mainURI, 1, `dml 1.4;
device dev;
import "defs.dml";
is dev_t;

template fsm {
	session int curr_state;
}

template fsm_state {
	param parent_fsm : fsm;
	param parent_fsm = cast(parent, fsm);
	method set() {
		parent_fsm;
	}
}

constant MY_CFG = cast(0, cfg_t);
bank b is base_t {
	param cfg = MY_CFG;
	method m() {
		cfg;
	}
}

method top() {
	this;
}
`)
	ctx := context.Background()

	cases := []struct {
		name     string
		uri      string
		pos      protocol.Position
		wantURI  string
		wantLine uint32
	}{
		{
			"same-template assigned param decl -> fsm",
			mainURI,
			protocol.Position{Line: 11, Character: 8},
			mainURI,
			5,
		},
		{
			"same-template assigned param usage -> fsm",
			mainURI,
			protocol.Position{Line: 13, Character: 4},
			mainURI,
			5,
		},
		{
			"inherited typed param override decl -> cfg_t",
			mainURI,
			protocol.Position{Line: 19, Character: 8},
			defsURI,
			1,
		},
		{
			"inherited typed param override usage -> cfg_t",
			mainURI,
			protocol.Position{Line: 21, Character: 4},
			defsURI,
			1,
		},
		{
			"top-level this -> device template",
			mainURI,
			protocol.Position{Line: 26, Character: 2},
			defsURI,
			5,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			locs, err := lsp.ResolveTypeDefinition(
				ctx,
				cache,
				tc.uri,
				"/ws",
				tc.pos,
			)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(locs) != 1 || string(locs[0].URI) != tc.wantURI ||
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

	// Standalone file without device decl resolves top-level `this` -> dev_t.
	noDevURI := "file:///ws/nodev.dml"
	_ = cache.Open(noDevURI, 1, `dml 1.4;
template dev_t { param dp = 1; }
is dev_t;
method top() { this; }
`)
	noDevLocs, err := lsp.ResolveTypeDefinition(
		ctx,
		cache,
		noDevURI,
		"/ws",
		protocol.Position{Line: 3, Character: 16},
	)
	if err != nil || len(noDevLocs) != 1 ||
		noDevLocs[0].Range.Start.Line != 1 {
		t.Fatalf(
			"expected dev_t at line 1 without device decl, got %+v (err=%v)",
			noDevLocs,
			err,
		)
	}
}

func TestTypeDefinition_ExternTypedefStruct(t *testing.T) {
	cache := lsp.NewFsCache()
	docURI := "file:///ws/ext_td.dml"
	_ = cache.Open(docURI, 1, `dml 1.4;
device dev;

extern typedef struct hw_ctx hw_ctx_t;
typedef struct hw_ctx {
	uint32 val;
} hw_ctx_def_t;

method f(hw_ctx_t *p) { p->val; }
`)
	ctx := context.Background()
	locs, err := lsp.ResolveTypeDefinition(
		ctx,
		cache,
		docURI,
		"/ws",
		protocol.Position{Line: 3, Character: 31},
	)
	if err != nil || len(locs) != 1 || locs[0].Range.Start.Line != 4 {
		t.Fatalf(
			"expected hw_ctx_t decl to resolve to line 4, got %+v (err=%v)",
			locs,
			err,
		)
	}
	defLocs, err := lsp.ResolveDefinition(
		ctx,
		cache,
		docURI,
		"/ws",
		protocol.Position{Line: 8, Character: 28},
	)
	if err != nil || len(defLocs) != 1 || defLocs[0].Range.Start.Line != 5 {
		t.Fatalf(
			"expected p->val via hw_ctx_t to resolve to line 5, got %+v (err=%v)",
			defLocs,
			err,
		)
	}
}
