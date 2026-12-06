// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lspbench_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.lsp.dev/protocol"
)

func TestBench_ImportChainDefinition(t *testing.T) {
	h := newBenchHarness(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Open only the top-level device file; regs.dml and types.dml remain
	// unopened in the simulated multi-directory filesystem.
	h.openVirtualFile(t, ctx, virtualDevicePath)

	// 1. import "hw/regs.dml"; resolved via scoped "devices/**" include rule.
	impLocs := h.definitionAt(
		t,
		ctx,
		virtualDevicePath,
		`import "hw/regs.dml";`,
		`"hw/regs.dml"`,
	)
	wantRegsURI := h.uriFor(t, virtualRegsPath)
	if len(impLocs) != 1 || impLocs[0].URI != wantRegsURI ||
		impLocs[0].Range.Start != (protocol.Position{Line: 0, Character: 0}) {
		t.Fatalf(
			"expected import target %s@0:0, got %+v",
			wantRegsURI,
			impLocs,
		)
	}

	// 2. Bank template defined in /workspace/libs/hw/regs.dml.
	bankTmplLocs := h.definitionAt(
		t,
		ctx,
		virtualDevicePath,
		"bank regs is basic_reg_bank",
		"basic_reg_bank",
	)
	h.assertLocationAt(
		t,
		bankTmplLocs,
		virtualRegsPath,
		"template basic_reg_bank",
		"basic_reg_bank",
	)

	// 3. Transitive constant and typedef from /workspace/shared/common/types.dml.
	magicLocs := h.definitionAt(
		t,
		ctx,
		virtualDevicePath,
		"param init_val = BASIC_MAGIC;",
		"BASIC_MAGIC",
	)
	h.assertLocationAt(
		t,
		magicLocs,
		virtualTypesPath,
		"constant BASIC_MAGIC",
		"BASIC_MAGIC",
	)

	cfgLocs := h.definitionAt(
		t,
		ctx,
		virtualDevicePath,
		"session basic_cfg_t active_cfg;",
		"basic_cfg_t",
	)
	h.assertLocationAt(
		t,
		cfgLocs,
		virtualTypesPath,
		"} basic_cfg_t;",
		"basic_cfg_t",
	)
}

func TestBench_ImplicitBuiltinsResolution(t *testing.T) {
	h := newBenchHarness(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	deviceSrc := h.vfs.contentFor(t, virtualDevicePath)
	if strings.Contains(deviceSrc, "dml-builtins.dml") {
		t.Fatal("device fixture must not explicitly import dml-builtins.dml")
	}

	h.openVirtualFile(t, ctx, virtualDevicePath)

	// 1. this.val inside register ctrl -> session uint64 val; in template register.
	pos := h.posInVirtualFile(
		t,
		virtualDevicePath,
		"return parent.status.val + this.val;",
		"this.val",
	)
	pos.Character += uint32(len("this."))
	valLocs := h.definitionAtPos(t, ctx, virtualDevicePath, pos)
	h.assertLocationAt(
		t,
		valLocs,
		virtualBuiltinsPath,
		"session uint64 val;",
		"val",
	)

	// 2. default(); inside method init() -> shared method init() default in template init.
	initLocs := h.definitionAt(
		t,
		ctx,
		virtualDevicePath,
		"default();",
		"default",
	)
	h.assertLocationAt(
		t,
		initLocs,
		virtualBuiltinsPath,
		"shared method init() default",
		"init",
	)

	// 3. parent inside template status_reg -> param parent auto; in template object.
	h.openVirtualFile(t, ctx, virtualRegsPath)
	parentLocs := h.definitionAt(
		t,
		ctx,
		virtualRegsPath,
		"parent.name;",
		"parent",
	)
	h.assertLocationAt(
		t,
		parentLocs,
		virtualBuiltinsPath,
		"param parent auto;",
		"parent",
	)
}

func TestBench_HierarchyAndParentResolution(t *testing.T) {
	h := newBenchHarness(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	h.openVirtualFile(t, ctx, virtualDevicePath)

	// 1. parent in `parent.status.val` inside register ctrl -> bank regs.
	parentLocs := h.definitionAt(
		t,
		ctx,
		virtualDevicePath,
		"return parent.status.val + this.val;",
		"parent",
	)
	h.assertLocationAt(
		t,
		parentLocs,
		virtualDevicePath,
		"bank regs is basic_reg_bank",
		"regs",
	)

	// 2. status in `parent.status.val` -> register status.
	statusPos := h.posInVirtualFile(
		t,
		virtualDevicePath,
		"return parent.status.val + this.val;",
		"parent.status",
	)
	statusPos.Character += uint32(len("parent."))
	statusLocs := h.definitionAtPos(t, ctx, virtualDevicePath, statusPos)
	h.assertLocationAt(
		t,
		statusLocs,
		virtualDevicePath,
		"register status size 4",
		"status",
	)

	// 3. dev.regs.ctrl.enable segments.
	chainLine := "dev.regs.ctrl.enable.set(1);"
	basePos := h.posInVirtualFile(t, virtualDevicePath, chainLine, chainLine)
	segments := []struct {
		offset     uint32
		lineAnchor string
		targetTok  string
	}{
		{0, "device basic_device;", "basic_device"},
		{uint32(len("dev.")), "bank regs is basic_reg_bank", "regs"},
		{uint32(len("dev.regs.")), "register ctrl size 4", "ctrl"},
		{uint32(len("dev.regs.ctrl.")), "field enable @ [0]", "enable"},
	}

	for _, seg := range segments {
		pos := basePos
		pos.Character += seg.offset
		segLocs := h.definitionAtPos(t, ctx, virtualDevicePath, pos)
		h.assertLocationAt(
			t,
			segLocs,
			virtualDevicePath,
			seg.lineAnchor,
			seg.targetTok,
		)
	}
}

func findDocSym(
	syms []protocol.DocumentSymbol,
	name string,
) (protocol.DocumentSymbol, bool) {
	for _, s := range syms {
		if s.Name == name {
			return s, true
		}
	}
	return protocol.DocumentSymbol{}, false
}

func TestBench_CrossFileReferencesAndDocumentSymbols(t *testing.T) {
	h := newBenchHarness(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Open only basic_device.dml; regs.dml and types.dml are discovered via
	// embedVFS directory traversal + import graph.
	docURI := h.openVirtualFile(t, ctx, virtualDevicePath)

	// 1. Cross-file References on basic_reg_bank.
	refPos := h.posInVirtualFile(
		t,
		virtualDevicePath,
		"bank regs is basic_reg_bank",
		"basic_reg_bank",
	)
	refs, err := h.client.References(ctx, &protocol.ReferenceParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
		Position:     refPos,
		Context:      protocol.ReferenceContext{IncludeDeclaration: true},
	})
	if err != nil {
		t.Fatalf("References(basic_reg_bank) failed: %v", err)
	}
	h.assertLocationAt(
		t,
		refs,
		virtualRegsPath,
		"template basic_reg_bank",
		"basic_reg_bank",
	)
	h.assertLocationAt(
		t,
		refs,
		virtualDevicePath,
		"bank regs is basic_reg_bank",
		"basic_reg_bank",
	)

	// 2. DocumentSymbol outline hierarchy on basic_device.dml.
	dsRes, err := h.client.DocumentSymbol(ctx, &protocol.DocumentSymbolParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: docURI},
	})
	if err != nil {
		t.Fatalf("DocumentSymbol failed: %v", err)
	}
	syms, ok := dsRes.(protocol.DocumentSymbolSlice)
	if !ok {
		t.Fatalf("expected protocol.DocumentSymbolSlice, got %T", dsRes)
	}

	for _, name := range []string{"basic_device", "active_cfg", "init"} {
		if _, found := findDocSym(syms, name); !found {
			t.Fatalf("missing top-level symbol %q in %+v", name, syms)
		}
	}
	regsSym, found := findDocSym(syms, "regs")
	if !found {
		t.Fatalf("missing bank symbol \"regs\" in %+v", syms)
	}
	ctrlSym, found := findDocSym(regsSym.Children, "ctrl")
	if !found {
		t.Fatalf("missing register \"ctrl\" under regs: %+v", regsSym.Children)
	}
	if _, found := findDocSym(ctrlSym.Children, "enable"); !found {
		t.Fatalf("missing field \"enable\" under ctrl: %+v", ctrlSym.Children)
	}
	if _, found := findDocSym(
		ctrlSym.Children,
		"read_with_sibling",
	); !found {
		t.Fatalf(
			"missing method \"read_with_sibling\" under ctrl: %+v",
			ctrlSym.Children,
		)
	}
	if _, found := findDocSym(regsSym.Children, "status"); !found {
		t.Fatalf(
			"missing register \"status\" under regs: %+v",
			regsSym.Children,
		)
	}
}
