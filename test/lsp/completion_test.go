// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp_test

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"github.com/timoschenko/dmltools/pkg/lsp"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

func parseCursor(
	t *testing.T,
	marked string,
) (string, protocol.Position) {
	t.Helper()
	const marker = "<CURSOR>"
	before, after, ok := strings.Cut(marked, marker)
	if !ok {
		t.Fatalf("missing %s marker in fixture", marker)
	}
	clean := before + after

	lineCount := strings.Count(before, "\n")
	line := uint32(lineCount) //nolint:gosec // non-negative line count
	lineStart := strings.LastIndexByte(before, '\n') + 1
	col := dmlast.UTF16Len(before[lineStart:])
	return clean, protocol.Position{Line: line, Character: col}
}

func completeSnippet(
	t *testing.T,
	marked string,
) (*protocol.CompletionList, protocol.Position) {
	t.Helper()
	return completeSnippetWithConfig(t, marked, "", nil)
}

func completeSnippetWithConfig(
	t *testing.T,
	marked string,
	wsRoot string,
	cfg *lsp.Config,
) (*protocol.CompletionList, protocol.Position) {
	t.Helper()
	clean, pos := parseCursor(t, marked)
	cache := lsp.NewFsCache()
	docPath := "/workspace/test.dml"
	if wsRoot != "" {
		docPath = filepath.Join(wsRoot, "test.dml")
	}
	docURI := string(uri.File(docPath))
	if err := cache.Open(docURI, 1, clean); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	list, err := lsp.Complete(
		context.Background(),
		cache,
		docURI,
		wsRoot,
		cfg,
		pos,
	)
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	return list, pos
}

func findItem(
	list *protocol.CompletionList,
	label string,
) (protocol.CompletionItem, bool) {
	if list == nil {
		return protocol.CompletionItem{}, false
	}
	for _, item := range list.Items {
		if item.Label == label {
			return item, true
		}
	}
	return protocol.CompletionItem{}, false
}

func itemLabels(list *protocol.CompletionList) []string {
	if list == nil {
		return nil
	}
	out := make([]string, len(list.Items))
	for i, it := range list.Items {
		out[i] = it.Label
	}
	return out
}

func assertHasLabels(
	t *testing.T,
	list *protocol.CompletionList,
	want ...string,
) {
	t.Helper()
	for _, label := range want {
		if _, ok := findItem(list, label); !ok {
			t.Fatalf(
				"expected completion %q, got labels %v",
				label,
				itemLabels(list),
			)
		}
	}
}

func assertLacksLabels(
	t *testing.T,
	list *protocol.CompletionList,
	unwanted ...string,
) {
	t.Helper()
	for _, label := range unwanted {
		if _, ok := findItem(list, label); ok {
			t.Fatalf(
				"did not expect completion %q, got labels %v",
				label,
				itemLabels(list),
			)
		}
	}
}

func assertSingleLinePlainTextEdit(
	t *testing.T,
	item protocol.CompletionItem,
	pos protocol.Position,
	wantText string,
	wantStartChar uint32,
	wantEndChar uint32,
) {
	t.Helper()
	if item.InsertTextFormat != protocol.InsertTextFormatPlainText {
		t.Fatalf(
			"item %q InsertTextFormat = %v, want PlainText",
			item.Label,
			item.InsertTextFormat,
		)
	}
	te, ok := item.TextEdit.(*protocol.TextEdit)
	if !ok || te == nil {
		t.Fatalf(
			"item %q missing *protocol.TextEdit: %T",
			item.Label,
			item.TextEdit,
		)
	}
	if te.NewText != wantText {
		t.Fatalf(
			"item %q TextEdit.NewText = %q, want %q",
			item.Label,
			te.NewText,
			wantText,
		)
	}
	if te.Range.Start.Line != pos.Line || te.Range.End.Line != pos.Line {
		t.Fatalf(
			"item %q TextEdit range not single-line at %d: %+v",
			item.Label,
			pos.Line,
			te.Range,
		)
	}
	if te.Range.Start.Character != wantStartChar ||
		te.Range.End.Character != wantEndChar {
		t.Fatalf(
			"item %q TextEdit range chars = [%d, %d), want [%d, %d)",
			item.Label,
			te.Range.Start.Character,
			te.Range.End.Character,
			wantStartChar,
			wantEndChar,
		)
	}
	if pos.Character < te.Range.Start.Character ||
		pos.Character > te.Range.End.Character {
		t.Fatalf(
			"item %q TextEdit range %+v does not contain cursor %+v",
			item.Label,
			te.Range,
			pos,
		)
	}
}

func docString(item protocol.CompletionItem) string {
	mc, ok := item.Documentation.(*protocol.MarkupContent)
	if !ok || mc == nil {
		return ""
	}
	return mc.Value
}

func asCompletionList(
	t *testing.T,
	res protocol.CompletionResult,
) *protocol.CompletionList {
	t.Helper()
	if res == nil {
		t.Fatal("expected non-nil CompletionResult")
	}
	list, ok := res.(*protocol.CompletionList)
	if !ok || list == nil {
		t.Fatalf("unexpected CompletionResult type %T (%+v)", res, res)
	}
	return list
}

func TestCompletion_CapabilitiesAndServerRoundTrip(t *testing.T) {
	h := setupLSPHarness(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wsRoot := t.TempDir()
	res, err := h.client.Initialize(ctx, &protocol.InitializeParams{
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File(wsRoot), Name: "ws"},
		}),
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if res.Capabilities.CompletionProvider == nil {
		t.Fatal("expected CompletionProvider capability to be advertised")
	}
	wantTriggers := []string{".", ">", `"`, "/"}
	if !slices.Equal(
		res.Capabilities.CompletionProvider.TriggerCharacters,
		wantTriggers,
	) {
		t.Fatalf(
			"TriggerCharacters = %v, want %v",
			res.Capabilities.CompletionProvider.TriggerCharacters,
			wantTriggers,
		)
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}

	docURI := uri.File(filepath.Join(wsRoot, "dev.dml"))
	src, pos := parseCursor(t, `dml 1.4;
device dev1;

bank regs {
    /// Control register.
    register cr0 size 4 @ 0x00 "Control zero";
    method touch() {
        this.<CURSOR>
    }
}
`)
	if err := h.client.DidOpen(ctx, &protocol.DidOpenTextDocumentParams{
		TextDocument: protocol.TextDocumentItem{
			URI:        docURI,
			LanguageID: "dml",
			Version:    1,
			Text:       src,
		},
	}); err != nil {
		t.Fatalf("DidOpen failed: %v", err)
	}
	waitFor(t, 2*time.Second, func() bool {
		return h.server.FsCache().HasOverlay(string(docURI))
	})

	compParams := &protocol.CompletionParams{
		Context: protocol.CompletionContext{
			TriggerKind:      protocol.CompletionTriggerKindTriggerCharacter,
			TriggerCharacter: new("."),
		},
	}
	compParams.TextDocument = protocol.TextDocumentIdentifier{URI: docURI}
	compParams.Position = pos
	rawRes, err := h.client.Completion(ctx, compParams)
	if err != nil {
		t.Fatalf("Completion RPC failed: %v", err)
	}
	list := asCompletionList(t, rawRes)
	assertHasLabels(t, list, "cr0", "touch", "parent")

	cr0, ok := findItem(list, "cr0")
	if !ok {
		t.Fatal("missing cr0")
	}
	if cr0.Kind != protocol.CompletionItemKindClass {
		t.Fatalf("cr0 kind = %v, want Class", cr0.Kind)
	}
	if d, _ := cr0.Detail.Get(); d != "register" {
		t.Fatalf("cr0 detail = %q, want %q", d, "register")
	}
	wantDoc := "Control register.\n\nControl zero"
	if got := docString(cr0); got != wantDoc {
		t.Fatalf("cr0 doc = %q, want %q", got, wantDoc)
	}
}

func TestCompletion_TriggerCharacterGuards(t *testing.T) {
	h := setupLSPHarness(t, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wsRoot := t.TempDir()
	_, err := h.client.Initialize(ctx, &protocol.InitializeParams{
		WorkspaceFolders: protocol.NewNullable([]protocol.WorkspaceFolder{
			{URI: uri.File(wsRoot), Name: "ws"},
		}),
	})
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}
	if err := h.client.Initialized(
		ctx,
		&protocol.InitializedParams{},
	); err != nil {
		t.Fatalf("Initialized failed: %v", err)
	}

	cases := []struct {
		name    string
		trigger string
		marked  string
	}{
		{
			name:    "gt_comparison",
			trigger: ">",
			marked: `dml 1.4;
device d;
method f(int x) {
    if (x ><CURSOR>) {}
}
`,
		},
		{
			name:    "arrow_method_return",
			trigger: ">",
			marked: `dml 1.4;
device d;
method f() -><CURSOR>
`,
		},
		{
			name:    "quote_non_import",
			trigger: `"`,
			marked: `dml 1.4;
device d;
method f() {
    local const char *s = "<CURSOR>";
}
`,
		},
		{
			name:    "slash_division",
			trigger: "/",
			marked: `dml 1.4;
device d;
method f(int a) -> (int) {
    return a /<CURSOR>;
}
`,
		},
		{
			name:    "dot_float_literal",
			trigger: ".",
			marked: `dml 1.4;
device d;
method f() {
    local double x = 12.<CURSOR>;
}
`,
		},
		{
			name:    "dot_ellipsis",
			trigger: ".",
			marked: `dml 1.4;
device d;
bank b {
    register r[i < ...<CURSOR>] size 4 @ i * 4;
}
`,
		},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			docURI := uri.File(filepath.Join(wsRoot, tc.name+".dml"))
			src, pos := parseCursor(t, tc.marked)
			if err := h.client.DidOpen(ctx, &protocol.DidOpenTextDocumentParams{
				TextDocument: protocol.TextDocumentItem{
					URI:        docURI,
					LanguageID: "dml",
					Version:    int32(i + 1), //nolint:gosec // small test index
					Text:       src,
				},
			}); err != nil {
				t.Fatalf("DidOpen failed: %v", err)
			}
			waitFor(t, 2*time.Second, func() bool {
				return h.server.FsCache().HasOverlay(string(docURI))
			})
			compParams := &protocol.CompletionParams{
				Context: protocol.CompletionContext{
					TriggerKind:      protocol.CompletionTriggerKindTriggerCharacter,
					TriggerCharacter: new(tc.trigger),
				},
			}
			compParams.TextDocument = protocol.TextDocumentIdentifier{
				URI: docURI,
			}
			compParams.Position = pos
			rawRes, err := h.client.Completion(ctx, compParams)
			if err != nil {
				t.Fatalf("Completion failed: %v", err)
			}
			list := asCompletionList(t, rawRes)
			if len(list.Items) != 0 {
				t.Fatalf(
					"expected empty completion for trigger %q, got %v",
					tc.trigger,
					itemLabels(list),
				)
			}
		})
	}
}

func TestCompletion_SuppressionContexts(t *testing.T) {
	cases := []struct {
		name   string
		marked string
	}{
		{
			name: "line_comment",
			marked: `dml 1.4;
device d;
// comment <CURSOR>
`,
		},
		{
			name: "block_comment_closed",
			marked: `dml 1.4;
device d;
/* block <CURSOR> */
`,
		},
		{
			name: "block_comment_unclosed",
			marked: `dml 1.4;
device d;
/* unclosed <CURSOR>
`,
		},
		{
			name: "embedded_c_header",
			marked: `dml 1.4;
device d;
header %{
    int c_var = 0; <CURSOR>
%}
`,
		},
		{
			name: "char_literal",
			marked: `dml 1.4;
device d;
method f() {
    local char c = '<CURSOR>';
}
`,
		},
		{
			name: "non_import_string",
			marked: `dml 1.4;
device d;
method f() {
    log info: "hello <CURSOR>";
}
`,
		},
		{
			name: "dml_1_2",
			marked: `dml 1.2;
device legacy;
method f() {
    <CURSOR>
}
`,
		},
		{
			name: "fresh_local_var_name",
			marked: `dml 1.4;
device d;
method f() {
    local uint32 <CURSOR>
}
`,
		},
		{
			name: "fresh_constant_name",
			marked: `dml 1.4;
device d;
constant <CURSOR>
`,
		},
		{
			name: "fresh_template_name",
			marked: `dml 1.4;
device d;
template <CURSOR>
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			list, _ := completeSnippet(t, tc.marked)
			if len(list.Items) != 0 {
				t.Fatalf(
					"expected suppressed completion, got %v",
					itemLabels(list),
				)
			}
		})
	}
}

func TestCompletion_MembersHierarchyTemplatesAndComposites(t *testing.T) {
	t.Run("object_templates_in_each_and_parent_dev", func(t *testing.T) {
		list, pos := completeSnippet(t, `dml 1.4;
device my_dev;

template base_reg {
    param reset_val = 0;
    /** Reset helper method. */
    shared method do_reset(uint32 mask) -> (bool ok);
}

template rw_reg is base_reg {
    param writable = true;
}

in each rw_reg {
    method sync_hw() {
        log info: "sync";
    }
}

bank regs {
    register cr0 size 4 @ 0x00 is rw_reg {
        field en @ [0] "Enable bit";
        method inspect() {
            this.<CURSOR>
        }
    }
    register status size 4 @ 0x04;
}
`)
		assertHasLabels(
			t,
			list,
			"en",
			"inspect",
			"parent",
			"writable",
			"reset_val",
			"do_reset",
			"sync_hw",
		)
		assertLacksLabels(t, list, "status", "regs")

		resetItem, ok := findItem(list, "do_reset")
		if !ok {
			t.Fatal("missing do_reset")
		}
		if d, _ := resetItem.Detail.Get(); d != "shared method(uint32 mask) -> (bool ok)" {
			t.Fatalf("do_reset detail = %q", d)
		}
		if doc := docString(resetItem); doc != "Reset helper method." {
			t.Fatalf("do_reset doc = %q", doc)
		}
		assertSingleLinePlainTextEdit(
			t,
			resetItem,
			pos,
			"do_reset",
			pos.Character,
			pos.Character,
		)
	})

	t.Run("parent_and_dev_chains", func(t *testing.T) {
		list, pos := completeSnippet(t, `dml 1.4;
device my_dev;

bank regs {
    register r1 size 4 @ 0x00 {
        method check() {
            this.parent.r<CURSOR>
        }
    }
    register r2 size 4 @ 0x04;
}
`)
		assertHasLabels(t, list, "r1", "r2")
		r2, _ := findItem(list, "r2")
		assertSingleLinePlainTextEdit(
			t,
			r2,
			pos,
			"r2",
			pos.Character-1,
			pos.Character,
		)

		devList, _ := completeSnippet(t, `dml 1.4;
device my_dev;
bank b1 {}
session int counter;
method top() {
    dev.<CURSOR>
}
`)
		assertHasLabels(t, devList, "b1", "counter", "top")
	})

	t.Run(
		"struct_pointer_array_typedef_cast_typeof_each_and_call",
		func(t *testing.T) {
			list, _ := completeSnippet(t, `dml 1.4;
device my_dev;

typedef struct {
    uint32 addr;
    const char *label;
} desc_t;

typedef struct {
    desc_t items[4];
    layout "little-endian" {
        uint16 lo;
        uint16 hi;
    } pair;
} box_t;

method make_box() -> (box_t *) {
    return NULL;
}

method test_ptr(box_t *bp) {
    bp-><CURSOR>
}
`)
			assertHasLabels(t, list, "items", "pair")

			arrList, _ := completeSnippet(t, `dml 1.4;
device my_dev;
typedef struct { uint32 addr; uint8 flags; } desc_t;
typedef struct { desc_t items[4]; } box_t;
method test_arr(box_t *bp) {
    bp->items[0].<CURSOR>
}
`)
			assertHasLabels(t, arrList, "addr", "flags")

			callList, _ := completeSnippet(t, `dml 1.4;
device my_dev;
typedef struct { uint32 val; } res_t;
method compute() -> (res_t) {
    local res_t r;
    return r;
}
method caller() {
    compute().<CURSOR>
}
`)
			assertHasLabels(t, callList, "val")

			eachList, _ := completeSnippet(t, `dml 1.4;
device my_dev;
template reg_t {
    param offset_val = 4;
}
bank b {
    register r1 size 4 @ 0x00 is reg_t;
    method walk() {
        foreach r in (each reg_t) {
            r.<CURSOR>
        }
    }
}
`)
			assertHasLabels(t, eachList, "offset_val")

			castList, _ := completeSnippet(t, `dml 1.4;
device my_dev;
typedef struct { uint64 handle; } info_t;
method test_cast(void *raw) {
    cast(raw, info_t *)-><CURSOR>
}
`)
			assertHasLabels(t, castList, "handle")

			typeofList, _ := completeSnippet(t, `dml 1.4;
device my_dev;
typedef struct { uint32 code; } msg_t;
method test_typeof(msg_t m) {
    local typeof(m) copy;
    copy.<CURSOR>
}
`)
			assertHasLabels(t, typeofList, "code")
		},
	)

	t.Run("broken_mid_edit_unclosed_brace", func(t *testing.T) {
		list, _ := completeSnippet(t, `dml 1.4;
device my_dev;
bank regs {
    register cr0 size 4 @ 0x00 {
        field en @ [0];
    }
    method m() {
        regs.cr0.<CURSOR>
`)
		assertHasLabels(t, list, "en")
	})
}

func TestCompletion_ImplicitBuiltinsTemplate(t *testing.T) {
	wsRoot := t.TempDir()
	incDir := filepath.Join(wsRoot, "include")
	writeTestFile(
		t,
		filepath.Join(incDir, "1.4", "dml-builtins.dml"),
		`dml 1.4;
template register {
    shared method get() -> (uint64);
    shared method set(uint64 value);
}
`,
	)
	cfg, err := lsp.NewConfig(lsp.RawConfig{
		Include: map[string][]string{
			"*": {incDir},
		},
	})
	if err != nil {
		t.Fatalf("NewConfig failed: %v", err)
	}

	list, _ := completeSnippetWithConfig(t, `dml 1.4;
device d;
bank b {
    register r size 4 @ 0x00 {
        method m() {
            this.<CURSOR>
        }
    }
}
`, wsRoot, cfg)
	assertHasLabels(t, list, "get", "set")
}

func TestCompletion_TemplatesAndImplement(t *testing.T) {
	list, _ := completeSnippet(t, `dml 1.4;
device d;

template alpha {}
template beta {}
template gamma is (alpha, <CURSOR>) {}
`)
	assertHasLabels(t, list, "beta")
	assertLacksLabels(t, list, "alpha", "gamma")

	inEachList, _ := completeSnippet(t, `dml 1.4;
device d;
template t1 {}
template t2 {}
in each (<CURSOR>) {
    param p = 1;
}
`)
	assertHasLabels(t, inEachList, "t1", "t2")

	seqList, _ := completeSnippet(t, `dml 1.4;
device d;
template reg_iface {}
method f() {
    local sequence(reg_<CURSOR>) items;
}
`)
	assertHasLabels(t, seqList, "reg_iface")

	implList, _ := completeSnippet(t, `dml 1.4;
device d;
connect irq {
    interface signal;
}
port p {
    implement sig<CURSOR>
}
`)
	assertHasLabels(t, implList, "signal")
}

func TestCompletion_ImportPaths(t *testing.T) {
	wsRoot := t.TempDir()
	incDir := filepath.Join(wsRoot, "sdk")
	writeTestFile(t, filepath.Join(wsRoot, "device.dml"), "dml 1.4;\n")
	writeTestFile(t, filepath.Join(wsRoot, "local_helper.dml"), "dml 1.4;\n")
	writeTestFile(t, filepath.Join(wsRoot, "sub", "nested.dml"), "dml 1.4;\n")
	writeTestFile(
		t,
		filepath.Join(incDir, "1.4", "dml-builtins.dml"),
		"dml 1.4;\n",
	)
	writeTestFile(
		t,
		filepath.Join(incDir, "1.4", "common", "pci.dml"),
		"dml 1.4;\n",
	)

	cfg, err := lsp.NewConfig(lsp.RawConfig{
		Include: map[string][]string{
			"*": {incDir},
		},
	})
	if err != nil {
		t.Fatalf("NewConfig failed: %v", err)
	}

	cache := lsp.NewFsCache()
	devPath := filepath.Join(wsRoot, "device.dml")
	devURI := string(uri.File(devPath))

	// Open unsaved overlay file in same dir to verify overlay discovery.
	if err := cache.Open(
		string(uri.File(filepath.Join(wsRoot, "unsaved_mod.dml"))),
		1,
		"dml 1.4;\n",
	); err != nil {
		t.Fatalf("Open overlay failed: %v", err)
	}

	// 1. Bare import: includes local, include 1.4/, overlay, and folders; excludes self and "1.4/".
	src1, pos1 := parseCursor(t, `dml 1.4;
device d;
import "<CURSOR>";
`)
	if err := cache.Open(devURI, 1, src1); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	list1, err := lsp.Complete(
		context.Background(),
		cache,
		devURI,
		wsRoot,
		cfg,
		pos1,
	)
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	assertHasLabels(
		t,
		list1,
		"local_helper.dml",
		"unsaved_mod.dml",
		"sub/",
		"dml-builtins.dml",
		"common/",
	)
	assertLacksLabels(t, list1, "device.dml", "1.4/")

	// 2. Subdirectory segment replacement: TextEdit only replaces after '/'.
	src2, pos2 := parseCursor(t, `dml 1.4;
device d;
import "common/p<CURSOR>";
`)
	if err := cache.Open(devURI, 2, src2); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	list2, err := lsp.Complete(
		context.Background(),
		cache,
		devURI,
		wsRoot,
		cfg,
		pos2,
	)
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	assertHasLabels(t, list2, "pci.dml")
	pciItem, _ := findItem(list2, "pci.dml")
	assertSingleLinePlainTextEdit(
		t,
		pciItem,
		pos2,
		"pci.dml",
		pos2.Character-1,
		pos2.Character,
	)

	// 3. "./" relative path omits include dirs.
	src3, pos3 := parseCursor(t, `dml 1.4;
device d;
import "./<CURSOR>
`)
	if err := cache.Open(devURI, 3, src3); err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	list3, err := lsp.Complete(
		context.Background(),
		cache,
		devURI,
		wsRoot,
		cfg,
		pos3,
	)
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	assertHasLabels(t, list3, "local_helper.dml", "sub/")
	assertLacksLabels(t, list3, "dml-builtins.dml")
}

func TestCompletion_DesignatedInitializers(t *testing.T) {
	list, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct {
    uint32 alpha;
    uint32 beta;
    uint32 gamma;
} cfg_t;

method init_cfg() {
    local cfg_t c = { .alpha = 1, .<CURSOR> };
}
`)
	assertHasLabels(t, list, "beta", "gamma")
	assertLacksLabels(t, list, "alpha")

	// Incomplete unclosed initializer fallback.
	incompleteList, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct {
    uint32 width;
    uint32 height;
} rect_t;

method f() {
    local rect_t r = { .<CURSOR>
`)
	assertHasLabels(t, incompleteList, "width", "height")
}

func TestCompletion_OverridesLogBitorderProvisionalAndTypes(t *testing.T) {
	t.Run("param_method_and_in_object_overrides", func(t *testing.T) {
		paramList, _ := completeSnippet(t, `dml 1.4;
device d;
template reg_base {
    param offset : uint64;
    param defined_here = 1;
    shared method read_reg() -> (uint64);
}
bank b {
    register r size 4 @ 0x00 is reg_base {
        param defined_here = 2;
        param <CURSOR>
    }
}
`)
		assertHasLabels(t, paramList, "offset")
		assertLacksLabels(t, paramList, "defined_here")
		offItem, _ := findItem(paramList, "offset")
		if d, _ := offItem.Detail.Get(); !strings.Contains(
			d,
			"param : uint64",
		) {
			t.Fatalf("offset detail = %q", d)
		}

		methodList, _ := completeSnippet(t, `dml 1.4;
device d;
template reg_base {
    shared method read_reg(uint64 mask) -> (uint64);
    method write_reg(uint64 val) default {}
}
bank b {
    register r size 4 @ 0x00 is reg_base {
        shared method <CURSOR>
    }
}
`)
		assertHasLabels(t, methodList, "read_reg", "write_reg")

		inBankList, _ := completeSnippet(t, `dml 1.4;
device d;
bank control_regs {}
bank status_regs {}
in bank <CURSOR>
`)
		assertHasLabels(t, inBankList, "control_regs", "status_regs")
	})

	t.Run("log_bitorder_provisional_and_types", func(t *testing.T) {
		logKindList, _ := completeSnippet(t, `dml 1.4;
device d;
method f() {
    log <CURSOR>
}
`)
		assertHasLabels(
			t,
			logKindList,
			"info",
			"warning",
			"error",
			"spec_viol",
			"unimpl",
			"critical",
		)

		lgList, _ := completeSnippet(t, `dml 1.4;
device d;
loggroup dma_lg;
method f() {
    log info, 2, <CURSOR>
}
`)
		assertHasLabels(t, lgList, "dma_lg")

		boList, _ := completeSnippet(t, `dml 1.4;
device d;
bitorder <CURSOR>
`)
		assertHasLabels(t, boList, "be", "le")

		provList, _ := completeSnippet(t, `dml 1.4;
provisional <CURSOR>
`)
		assertHasLabels(t, provList, "explicit_param_decls", "simics_util_vect")

		typeList, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct { int x; } custom_t;
extern struct raw_tag { int y; };
method f() {
    local <CURSOR>
}
`)
		assertHasLabels(
			t,
			typeList,
			"custom_t",
			"raw_tag",
			"uint32",
			"bool",
			"const",
			"struct",
		)

		tagList, _ := completeSnippet(t, `dml 1.4;
device d;
extern struct my_s { int a; };
extern union my_u { int b; };
method f() {
    local struct <CURSOR>
}
`)
		assertHasLabels(t, tagList, "my_s")
		assertLacksLabels(t, tagList, "my_u")
	})
}

func TestCompletion_ScopingCrossFileDefinesHashAndUTF16(t *testing.T) {
	t.Run("lexical_shadowing_order_and_stmt_keywords", func(t *testing.T) {
		list, _ := completeSnippet(t, `dml 1.4;
device d;
constant GLOBAL_C = 1;
bank b {
    method calc(uint32 arg_x) {
        local uint32 before_cur = 1;
        <CURSOR>
        local uint32 after_cur = 2;
    }
}
`)
		assertHasLabels(
			t,
			list,
			"arg_x",
			"before_cur",
			"GLOBAL_C",
			"this",
			"parent",
			"dev",
			"local",
			"foreach",
			"#if",
		)
		assertLacksLabels(t, list, "after_cur")

		// Ranking: local/param (tier 0) precedes global/keyword (tier 2/3).
		argItem, _ := findItem(list, "arg_x")
		globItem, _ := findItem(list, "GLOBAL_C")
		sArg, _ := argItem.SortText.Get()
		sGlob, _ := globItem.SortText.Get()
		if sArg >= sGlob {
			t.Fatalf(
				"expected arg_x sortText (%q) < GLOBAL_C (%q)",
				sArg,
				sGlob,
			)
		}
	})

	t.Run("hash_directive_prefix_textedit", func(t *testing.T) {
		list, pos := completeSnippet(t, `dml 1.4;
device d;
method f() {
    #i<CURSOR>
}
`)
		ifItem, ok := findItem(list, "#if")
		if !ok {
			t.Fatalf("expected #if completion, got %v", itemLabels(list))
		}
		assertSingleLinePlainTextEdit(
			t,
			ifItem,
			pos,
			"#if",
			pos.Character-2,
			pos.Character,
		)
	})

	t.Run("utf16_surrogate_pair_column", func(t *testing.T) {
		list, pos := completeSnippet(t, `dml 1.4;
device d;
constant MY_VAL = 1;
method f() {
    /* 😀 */ MY_<CURSOR>
}
`)
		item, ok := findItem(list, "MY_VAL")
		if !ok {
			t.Fatal("missing MY_VAL")
		}
		assertSingleLinePlainTextEdit(
			t,
			item,
			pos,
			"MY_VAL",
			pos.Character-3,
			pos.Character,
		)
	})

	t.Run("cross_file_unit_isolation_and_defines", func(t *testing.T) {
		wsRoot := t.TempDir()
		writeTestFile(t, filepath.Join(wsRoot, "dev_a.dml"), `dml 1.4;
device dev_a;
import "shared_a.dml";
import "impl_a.dml";
`)
		writeTestFile(t, filepath.Join(wsRoot, "shared_a.dml"), `dml 1.4;
constant SHARED_CONST = 7;
template shared_tmpl {
    param tparam = 1;
}
`)
		writeTestFile(t, filepath.Join(wsRoot, "unrelated.dml"), `dml 1.4;
device dev_b;
constant UNRELATED_CONST = 99;
`)
		implPath := filepath.Join(wsRoot, "impl_a.dml")
		implMarked := `dml 1.4;
method run() {
    local int x = <CURSOR>
}
`
		clean, pos := parseCursor(t, implMarked)
		writeTestFile(t, implPath, clean)

		cfg, err := lsp.NewConfig(lsp.RawConfig{
			Define: map[string]map[string]lsp.DefineValue{
				"*": {
					"FEATURE_FLAG": lsp.BoolDefine(true),
				},
			},
		})
		if err != nil {
			t.Fatalf("NewConfig failed: %v", err)
		}

		cache := lsp.NewFsCache()
		implURI := string(uri.File(implPath))
		if err := cache.Open(implURI, 1, clean); err != nil {
			t.Fatalf("Open failed: %v", err)
		}

		list, err := lsp.Complete(
			context.Background(),
			cache,
			implURI,
			wsRoot,
			cfg,
			pos,
		)
		if err != nil {
			t.Fatalf("Complete failed: %v", err)
		}
		assertHasLabels(t, list, "SHARED_CONST", "FEATURE_FLAG")
		assertLacksLabels(t, list, "UNRELATED_CONST")
	})
}

func TestCompletion_UnclosedNestedScopesAndRecovery(t *testing.T) {
	t.Run("unclosed_nested_method_blank_line", func(t *testing.T) {
		list, _ := completeSnippet(t, `dml 1.4;
device my_dev;
bank regs {
    register cr0 size 4 @ 0x00 {
        field en @ [0];
        method inspect(uint32 arg1) {
            local uint32 loc1 = 1;
            <CURSOR>
`)
		assertHasLabels(t, list, "arg1", "loc1", "en", "this", "parent")
	})

	t.Run("unclosed_nested_register_param_override", func(t *testing.T) {
		list, _ := completeSnippet(t, `dml 1.4;
device my_dev;
template bank_base {
    param bank_param = 1;
}
template reg_base {
    param reg_param = 2;
}
bank regs is bank_base {
    register cr0 size 4 @ 0x00 is reg_base {
        param <CURSOR>
`)
		assertHasLabels(t, list, "reg_param")
		assertLacksLabels(t, list, "bank_param")
	})

	t.Run("earlier_closed_bank_before_unclosed_in_each", func(t *testing.T) {
		list, _ := completeSnippet(t, `dml 1.4;
device my_dev;
template my_tmpl {
    param tmpl_p = 1;
}
bank b1 {
    register wrong_r size 4 @ 0x00;
}
in each my_tmpl {
    <CURSOR>
`)
		assertLacksLabels(t, list, "wrong_r")
	})

	t.Run("unclosed_foreach_block_scope", func(t *testing.T) {
		list, _ := completeSnippet(t, `dml 1.4;
device my_dev;
template reg_t {
    param offset_val = 4;
}
bank b {
    method walk() {
        foreach r in (each reg_t) {
            r.<CURSOR>
`)
		assertHasLabels(t, list, "offset_val")
	})
}

func TestCompletion_DesignatedInitializersEdgeCases(t *testing.T) {
	t.Run("prefix_on_existing_field_and_later_exclusion", func(t *testing.T) {
		list, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct {
    uint32 alpha;
    uint32 beta;
    uint32 gamma;
} cfg_t;
method init_cfg() {
    local cfg_t c = { .alpha = 1, .bet<CURSOR>a = 2, .gamma = 3 };
}
`)
		assertHasLabels(t, list, "beta")
		assertLacksLabels(t, list, "alpha", "gamma")
	})

	t.Run("nested_struct_with_prefix", func(t *testing.T) {
		list, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct {
    uint32 inner_x;
    uint32 inner_y;
} inner_t;
typedef struct {
    inner_t sub;
    uint32 top_z;
} outer_t;
method init_nested() {
    local outer_t o = { .sub = { .in<CURSOR>ner_x = 1 } };
}
`)
		assertHasLabels(t, list, "inner_x", "inner_y")
		assertLacksLabels(t, list, "sub", "top_z")
	})

	t.Run("cast_designated_initializer", func(t *testing.T) {
		list, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct {
    uint32 alpha;
    uint32 beta;
} cfg_t;
method f() {
    local cfg_t c = cast({ .be<CURSOR> }, cfg_t);
}
`)
		assertHasLabels(t, list, "beta")
	})
}

func TestCompletion_IterVarsAndPreprocLocals(t *testing.T) {
	t.Run("foreach_over_sequence_and_list", func(t *testing.T) {
		seqList, _ := completeSnippet(t, `dml 1.4;
device d;
template reg_t {}
method walk(sequence(reg_t) items) {
    foreach item in (items) {
        <CURSOR>
    }
}
`)
		assertHasLabels(t, seqList, "item")

		litList, _ := completeSnippet(t, `dml 1.4;
device d;
method walk() {
    foreach n in ([1, 2, 3]) {
        <CURSOR>
    }
}
`)
		assertHasLabels(t, litList, "n")

		inIterList, _ := completeSnippet(t, `dml 1.4;
device d;
method walk(int list_arg) {
    foreach item in (<CURSOR>) {
    }
}
`)
		assertHasLabels(t, inIterList, "list_arg")
		assertLacksLabels(t, inIterList, "item")
	})

	t.Run("preproc_if_else_duplicate_locals", func(t *testing.T) {
		ifList, _ := completeSnippet(t, `dml 1.4;
device d;
method calc() {
    #if (defined(USE_64)) {
        local uint64 val = 1;
        <CURSOR>
    } #else {
        local uint32 val = 2;
    }
}
`)
		ifItem, ok := findItem(ifList, "val")
		if !ok {
			t.Fatalf("expected val in #if branch, got %v", itemLabels(ifList))
		}
		if d, _ := ifItem.Detail.Get(); d != "uint64" {
			t.Fatalf("#if val detail = %q, want uint64", d)
		}

		elseList, _ := completeSnippet(t, `dml 1.4;
device d;
method calc() {
    #if (defined(USE_64)) {
        local uint64 val = 1;
    } #else {
        local uint32 val = 2;
        <CURSOR>
    }
}
`)
		elseItem, ok := findItem(elseList, "val")
		if !ok {
			t.Fatalf(
				"expected val in #else branch, got %v",
				itemLabels(elseList),
			)
		}
		if d, _ := elseItem.Detail.Get(); d != "uint32" {
			t.Fatalf("#else val detail = %q, want uint32", d)
		}
	})
}

func TestCompletion_BracketsSwitchAndDeclExpressions(t *testing.T) {
	t.Run("array_and_bitrange_bounds", func(t *testing.T) {
		bufList, _ := completeSnippet(t, `dml 1.4;
device d;
constant BUF_LEN = 64;
method f() {
    local uint8 buf[BUF_<CURSOR>];
}
`)
		assertHasLabels(t, bufList, "BUF_LEN")

		structList, _ := completeSnippet(t, `dml 1.4;
device d;
constant MAX_ITEMS = 16;
typedef struct {
    uint32 items[MAX_<CURSOR>];
} tbl_t;
`)
		assertHasLabels(t, structList, "MAX_ITEMS")

		bfList, _ := completeSnippet(t, `dml 1.4;
device d;
constant HI_BIT = 7;
typedef bitfields 32 {
    uint4 mode @ [HI_<CURSOR>:0];
} bf_t;
`)
		assertHasLabels(t, bfList, "HI_BIT")

		regBoundList, _ := completeSnippet(t, `dml 1.4;
device d;
constant NUM_REGS = 4;
bank b {
    register r[i < NUM_<CURSOR>] size 4 @ i * 4;
}
`)
		assertHasLabels(t, regBoundList, "NUM_REGS")

		regIdxList, _ := completeSnippet(t, `dml 1.4;
device d;
constant NUM_REGS = 4;
bank b {
    register r[<CURSOR>] size 4 @ 0x0;
}
`)
		if len(regIdxList.Items) != 0 {
			t.Fatalf(
				"expected suppressed array index slot, got %v",
				itemLabels(regIdxList),
			)
		}

		fieldBitList, _ := completeSnippet(t, `dml 1.4;
device d;
constant MSB_BIT = 3;
bank b {
    register r size 4 @ 0x0 {
        field f @ [MSB_<CURSOR>:0];
    }
}
`)
		assertHasLabels(t, fieldBitList, "MSB_BIT")

		paramArrList, _ := completeSnippet(t, `dml 1.4;
device d;
constant LEN_MAX = 8;
method m(uint8 a[LEN_<CURSOR>]) {}
`)
		assertHasLabels(t, paramArrList, "LEN_MAX")
	})

	t.Run("switch_case_and_default_arms", func(t *testing.T) {
		stmtList, _ := completeSnippet(t, `dml 1.4;
device d;
method handle(uint32 cmd) {
    switch (cmd) {
    case 0:
    case 1:
        <CURSOR>
    }
}
`)
		assertHasLabels(t, stmtList, "local", "return", "break", "log")

		localTypeList, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct { int x; } custom_t;
method handle(uint32 cmd) {
    switch (cmd) {
    case 0:
        local <CURSOR>
    }
}
`)
		assertHasLabels(t, localTypeList, "uint32", "custom_t")

		logKindList, _ := completeSnippet(t, `dml 1.4;
device d;
method handle(uint32 cmd) {
    switch (cmd) {
    default:
        log <CURSOR>
    }
}
`)
		assertHasLabels(t, logKindList, "info", "error")

		caseExprList, _ := completeSnippet(t, `dml 1.4;
device d;
constant CMD_READ = 1;
method handle(uint32 cmd) {
    switch (cmd) {
    case CMD_<CURSOR>
    }
}
`)
		assertHasLabels(t, caseExprList, "CMD_READ")
	})

	t.Run("decl_rhs_expressions", func(t *testing.T) {
		constList, _ := completeSnippet(t, `dml 1.4;
device d;
constant BASE_VAL = 1;
constant X = BASE_<CURSOR>
`)
		assertHasLabels(t, constList, "BASE_VAL")

		paramList, _ := completeSnippet(t, `dml 1.4;
device d;
constant DEF_VAL = 2;
bank b {
    param p = DEF_<CURSOR>
}
`)
		assertHasLabels(t, paramList, "DEF_VAL")

		sessionList, _ := completeSnippet(t, `dml 1.4;
device d;
constant INIT_VAL = 3;
session int s = INIT_<CURSOR>
`)
		assertHasLabels(t, sessionList, "INIT_VAL")

		offsetList, _ := completeSnippet(t, `dml 1.4;
device d;
constant STRIDE_VAL = 4;
bank b {
    register r[i < 4] size 4 @ i * STRIDE_<CURSOR>
}
`)
		assertHasLabels(t, offsetList, "STRIDE_VAL")
	})
}

func TestCompletion_StructTagsExcludeTypedefAliases(t *testing.T) {
	tagList, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct { int x; } custom_t;
typedef struct raw_s { int y; } raw_t;
extern struct my_s { int a; };
extern union my_u { int b; };
method f() {
    local struct <CURSOR>
}
`)
	assertHasLabels(t, tagList, "my_s", "raw_s")
	assertLacksLabels(t, tagList, "custom_t", "raw_t", "my_u")

	typeList, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct { int x; } custom_t;
typedef struct raw_s { int y; } raw_t;
method f() {
    local <CURSOR>
}
`)
	assertHasLabels(t, typeList, "custom_t", "raw_t", "raw_s")
}

func TestCompletion_MethodIdentTemplateSelfAndImportSlash(t *testing.T) {
	t.Run("method_as_identifier_arrow", func(t *testing.T) {
		identList, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct { uint32 code; } target_t;
typedef struct { target_t *method; } req_t;
method handle(req_t *req) {
    req->method-><CURSOR>
}
`)
		assertHasLabels(t, identList, "code")

		paramTypeofList, _ := completeSnippet(t, `dml 1.4;
device d;
typedef struct { uint32 code; } box_t;
session box_t *bp;
method f(typeof(bp-><CURSOR>) x) {}
`)
		assertHasLabels(t, paramTypeofList, "code")
	})

	t.Run("template_body_self_exclusion_and_headers", func(t *testing.T) {
		bodyIsList, _ := completeSnippet(t, `dml 1.4;
device d;
template alpha {}
template beta {}
template foo {
    is <CURSOR>
}
`)
		assertHasLabels(t, bodyIsList, "alpha", "beta")
		assertLacksLabels(t, bodyIsList, "foo")

		bodyIsParenList, _ := completeSnippet(t, `dml 1.4;
device d;
template alpha {}
template beta {}
template foo {
    is (alpha, <CURSOR>)
}
`)
		assertHasLabels(t, bodyIsParenList, "beta")
		assertLacksLabels(t, bodyIsParenList, "alpha", "foo")

		tmplHdrList, _ := completeSnippet(t, `dml 1.4;
device d;
template register <CURSOR>
`)
		assertHasLabels(t, tmplHdrList, "is")
		assertLacksLabels(t, tmplHdrList, "size")

		bankHdrList, _ := completeSnippet(t, `dml 1.4;
device d;
bank b <CURSOR>
`)
		assertHasLabels(t, bankHdrList, "is")
		assertLacksLabels(t, bankHdrList, "size")

		regHdrList, _ := completeSnippet(t, `dml 1.4;
device d;
bank b {
    register r <CURSOR>
}
`)
		assertHasLabels(t, regHdrList, "size", "is")

		inDirList, _ := completeSnippet(t, `dml 1.4;
device d;
in <CURSOR>
`)
		assertHasLabels(t, inDirList, "each", "bank", "register")
	})

	t.Run("import_dir_before_existing_slash", func(t *testing.T) {
		wsRoot := t.TempDir()
		writeTestFile(t, filepath.Join(wsRoot, "device.dml"), "dml 1.4;\n")
		writeTestFile(
			t,
			filepath.Join(wsRoot, "common", "pci.dml"),
			"dml 1.4;\n",
		)
		src, pos := parseCursor(t, `dml 1.4;
device d;
import "co<CURSOR>/pci.dml";
`)
		cache := lsp.NewFsCache()
		devURI := string(uri.File(filepath.Join(wsRoot, "device.dml")))
		if err := cache.Open(devURI, 1, src); err != nil {
			t.Fatalf("Open failed: %v", err)
		}
		list, err := lsp.Complete(
			context.Background(),
			cache,
			devURI,
			wsRoot,
			nil,
			pos,
		)
		if err != nil {
			t.Fatalf("Complete failed: %v", err)
		}
		commonItem, ok := findItem(list, "common/")
		if !ok {
			t.Fatalf(
				"expected common/ completion, got %v",
				itemLabels(list),
			)
		}
		assertSingleLinePlainTextEdit(
			t,
			commonItem,
			pos,
			"common",
			pos.Character-2,
			pos.Character,
		)
	})
}
