// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestCursorNavigation(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"device my_dev;",
		"bank b {",
		"    register r size 4 {",
		"        method compute(int a) -> (int res) {",
		"            local int v = a + 1;",
		"            return v;",
		"        }",
		"    }",
		"}",
	}, "\n") + "\n"

	f := dmlast.ParseString("nav.dml", code, dmlast.ParseFull)
	in := dmlast.NewInspector(f)

	root := in.Root()
	if !root.Valid() {
		t.Fatal("expected valid Root cursor")
	}
	if _, hasParent := root.Parent(); hasParent {
		t.Fatal("Root cursor should not have a parent")
	}

	var childCount int
	for range root.Children() {
		childCount++
	}
	if childCount == 0 {
		t.Fatal("expected root Children to yield directives and decls")
	}

	vOffset := strings.LastIndex(code, "return v;") + len("return ")
	cur, ok := root.FindByPos(vOffset)
	if !ok || !cur.Valid() {
		t.Fatalf("FindByPos(%d) failed", vOffset)
	}
	if id, isID := dmlast.As[dmlast.Ident](cur); !isID || id.Name() != "v" {
		t.Fatalf("expected Ident(v) at offset %d, got %T", vOffset, cur.Node())
	}

	_, meth, hasMethod := dmlast.Enclosing[dmlast.MethodDecl](cur)
	if !hasMethod || meth.Name().Name() != "compute" {
		t.Fatalf("Enclosing[MethodDecl] failed: %v", hasMethod)
	}
	oCur, hasObj := cur.Enclosing(dmlast.KindObjectDecl)
	if !hasObj {
		t.Fatalf("Enclosing(KindObjectDecl) failed")
	}
	if obj, ok := dmlast.As[dmlast.ObjectDecl](oCur); !ok ||
		obj.Name().Name() != "r" {
		t.Fatalf("Enclosing(KindObjectDecl) expected r, got %+v", oCur.Node())
	}
}

func TestCursorZeroValueAndPreorder(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"device d;",
		"header %{ int h; %}",
		"_header %{ int h2; %}",
		"footer %{ int f; %}",
	}, "\n") + "\n"

	f := dmlast.ParseString("cursor.dml", code, dmlast.ParseFull)
	if f.HasSyntaxErrors() {
		t.Fatalf("unexpected syntax errors: %+v", f.Diagnostics())
	}

	in := dmlast.NewInspector(f)
	var count int
	for range in.Root().Preorder(dmlast.KindCCodeDecl) {
		count++
	}
	if count != 3 {
		t.Fatalf("expected 3 CCodeDecl nodes, got %d", count)
	}

	var emptyCur dmlast.Cursor
	if emptyCur.Valid() || emptyCur.Node() != nil {
		t.Fatal("expected zero Cursor to be invalid")
	}
	if _, ok := emptyCur.Parent(); ok {
		t.Fatal("expected zero Cursor Parent() == false")
	}
	if _, ok := emptyCur.Enclosing(dmlast.KindFile); ok {
		t.Fatal("expected zero Cursor Enclosing() == false")
	}
	if _, _, ok := dmlast.Enclosing[dmlast.File](emptyCur); ok {
		t.Fatal("expected zero Cursor Enclosing[File]() == false")
	}
	if _, ok := emptyCur.FindByPos(0); ok {
		t.Fatal("expected zero Cursor FindByPos() == false")
	}
}

func TestCursorFindByPos_WrapperTypesAndBoundary(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"// doc comment",
		"typedef struct pkt { uint32 id; } pkt_t;",
		"typedef void (*cb_t)(pkt_t *x);",
	}, "\n") + "\n"

	f := dmlast.ParseString("wrappers.dml", code, dmlast.ParseFull)
	if f.HasSyntaxErrors() {
		t.Fatalf("unexpected syntax errors: %+v", f.Diagnostics())
	}
	in := dmlast.NewInspector(f)
	root := in.Root()

	xOff := strings.LastIndex(code, "*x") + 1
	curX, ok := root.FindByPos(xOff)
	if !ok {
		t.Fatalf("FindByPos(%d) on *x failed", xOff)
	}
	if id, isID := dmlast.As[dmlast.Ident](curX); !isID || id.Name() != "x" {
		t.Fatalf(
			"expected Ident(x) at %d, got %T (%+v)",
			xOff,
			curX.Node(),
			curX.Node(),
		)
	}

	pktOff := strings.LastIndex(code, "pkt_t *x")
	curPkt, ok := root.FindByPos(pktOff)
	if !ok {
		t.Fatalf("FindByPos(%d) on pkt_t failed", pktOff)
	}
	if id, isID := dmlast.As[dmlast.Ident](curPkt); !isID ||
		id.Name() != "pkt_t" {
		t.Fatalf(
			"expected Ident(pkt_t) at %d, got %T (%+v)",
			pktOff,
			curPkt.Node(),
			curPkt.Node(),
		)
	}

	// Direct FindByPos on an enclosing PointerType cursor whose span only
	// covers `*`.
	ptrCur, hasPtr := curPkt.Enclosing(dmlast.KindPointerType)
	if !hasPtr {
		t.Fatal("expected enclosing PointerType for pkt_t")
	}
	curFromPtr, ok := ptrCur.FindByPos(pktOff)
	if !ok {
		t.Fatalf("PointerType.FindByPos(%d) failed", pktOff)
	}
	if id, isID := dmlast.As[dmlast.Ident](curFromPtr); !isID ||
		id.Name() != "pkt_t" {
		t.Fatalf(
			"expected Ident(pkt_t) from PointerType, got %T",
			curFromPtr.Node(),
		)
	}
	if _, ok := ptrCur.FindByPos(0); ok {
		t.Fatal("expected PointerType.FindByPos(0) outside subtree == false")
	}

	// Attached doc comment lookup through Documented declaration.
	docOff := strings.Index(code, "doc comment")
	curDoc, ok := root.FindByPos(docOff)
	if !ok {
		t.Fatalf("FindByPos(%d) on doc comment failed", docOff)
	}
	if _, isComment := dmlast.As[dmlast.Comment](curDoc); !isComment {
		t.Fatalf(
			"expected Comment at doc comment offset %d, got %T",
			docOff,
			curDoc.Node(),
		)
	}

	// Out-of-bounds and EOF boundary checks.
	if _, ok := root.FindByPos(-1); ok {
		t.Fatal("expected FindByPos(-1) == false")
	}
	if _, ok := root.FindByPos(len(code) + 10); ok {
		t.Fatal("expected FindByPos(past EOF) == false")
	}
	if curEOF, ok := root.FindByPos(len(code)); !ok || !curEOF.Valid() {
		t.Fatalf("expected FindByPos(EOF=%d) == true", len(code))
	}
}
