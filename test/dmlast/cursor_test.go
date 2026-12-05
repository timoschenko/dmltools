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
	if id, isID := cur.Node().(*dmlast.Ident); !isID || id.Name != "v" {
		t.Fatalf("expected *Ident(v) at offset %d, got %T", vOffset, cur.Node())
	}

	mCur, hasMethod := cur.Enclosing((*dmlast.MethodDecl)(nil))
	if !hasMethod || mCur.Node().(*dmlast.MethodDecl).Name.Name != "compute" {
		t.Fatalf("Enclosing(MethodDecl) failed: %v", hasMethod)
	}
	oCur, hasObj := cur.Enclosing((*dmlast.ObjectDecl)(nil))
	if !hasObj || oCur.Node().(*dmlast.ObjectDecl).Name.Name != "r" {
		t.Fatalf("Enclosing(ObjectDecl) expected r, got %+v", oCur.Node())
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
	if f.HasSyntaxErrors {
		t.Fatalf("unexpected syntax errors: %+v", f.Diagnostics)
	}

	in := dmlast.NewInspector(f)
	var count int
	for range in.Root().Preorder((*dmlast.CCodeDecl)(nil)) {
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
	if _, ok := emptyCur.Enclosing((*dmlast.File)(nil)); ok {
		t.Fatal("expected zero Cursor Enclosing() == false")
	}
	if _, ok := emptyCur.FindByPos(0); ok {
		t.Fatal("expected zero Cursor FindByPos() == false")
	}
}
