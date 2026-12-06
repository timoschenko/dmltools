// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestGenericQueriesAndCapabilities(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"// device doc",
		"device my_dev;",
		"template base_t {}",
		"template ext_t is (base_t) {",
		"    param x = 1;",
		"}",
		"typedef struct tag_s { uint32 a; } s_t;",
		"typedef union tag_u { uint32 b; } u_t;",
		"// bank doc",
		"bank b is (ext_t) {",
		"    is base_t;",
		"    #if (true) {",
		"        param conditional_p = 1;",
		"    }",
		"    register r size 4 {",
		"        method compute(int n) {",
		"            foreach item in ([1, 2]) {",
		"                if (item == 1) { continue; }",
		"                break;",
		"            }",
		"            select s in ([1]) where (true) {",
		"                throw;",
		"            }",
		"        }",
		"    }",
		"}",
		"in each ext_t {",
		"    param p = 2;",
		"}",
	}, "\n") + "\n"

	f := dmlast.ParseString("caps.dml", code, dmlast.ParseFull)
	if f.HasSyntaxErrors() {
		t.Fatalf("unexpected syntax errors: %+v", f.Diagnostics())
	}
	in := dmlast.NewInspector(f)

	var tmplLists int
	for td := range dmlast.Preorder[dmlast.Templated](in) {
		if len(td.Templates()) > 0 {
			tmplLists++
		}
	}
	if tmplLists != 4 {
		t.Fatalf("expected 4 Templated nodes with refs, got %d", tmplLists)
	}

	var composites int
	for ct := range dmlast.Preorder[dmlast.CompositeType](in) {
		if len(ct.Fields()) == 1 {
			composites++
		}
	}
	if composites != 2 {
		t.Fatalf("expected 2 CompositeType nodes, got %d", composites)
	}

	var docTexts []string
	for d := range dmlast.Preorder[dmlast.Documented](in) {
		if d.Doc() != nil {
			docTexts = append(docTexts, d.Doc().Text())
		}
	}
	if len(docTexts) != 2 {
		t.Fatalf("expected 2 documented nodes, got %v", docTexts)
	}

	var iterVars []string
	for cur, it := range dmlast.PreorderCursors[dmlast.IterStmt](in.Root()) {
		if it.Var() != nil {
			iterVars = append(iterVars, it.Var().Name())
		}
		_, cont, ok := dmlast.Enclosing[dmlast.DeclContainer](cur)
		if !ok || len(cont.Decls()) == 0 {
			t.Fatalf("expected enclosing DeclContainer for %T", it)
		}
	}
	if !slices.Equal(iterVars, []string{"item", "s"}) {
		t.Fatalf("IterStmt vars = %v, want [item s]", iterVars)
	}

	// Verify IfDecl does not implement DeclContainer: Enclosing[DeclContainer]
	// from inside `#if` must resolve to the enclosing ObjectDecl ("b").
	var condParamCur dmlast.Cursor
	for cur, pd := range dmlast.PreorderCursors[dmlast.ParamDecl](in.Root()) {
		if pd.Name() != nil && pd.Name().Name() == "conditional_p" {
			condParamCur = cur
			break
		}
	}
	if !condParamCur.Valid() {
		t.Fatal("expected to find conditional_p ParamDecl")
	}
	_, enclosingObj, ok := dmlast.Enclosing[dmlast.DeclContainer](condParamCur)
	if !ok {
		t.Fatal("expected Enclosing[DeclContainer] inside #if to succeed")
	}
	if obj, isObj := enclosingObj.(dmlast.ObjectDecl); !isObj ||
		obj.Name() == nil || obj.Name().Name() != "b" {
		t.Fatalf(
			"expected Enclosing[DeclContainer] to skip IfDecl and return bank b, got %T",
			enclosingObj,
		)
	}

	// Early termination in Preorder and PreorderCursors.
	var earlyCount int
	for range dmlast.Preorder[dmlast.Node](in) {
		earlyCount++
		if earlyCount == 2 {
			break
		}
	}
	if earlyCount != 2 {
		t.Fatalf("Preorder early break count = %d, want 2", earlyCount)
	}
	var earlyCursorCount int
	for range dmlast.PreorderCursors[dmlast.Node](in.Root()) {
		earlyCursorCount++
		if earlyCursorCount == 2 {
			break
		}
	}
	if earlyCursorCount != 2 {
		t.Fatalf("PreorderCursors early break = %d, want 2", earlyCursorCount)
	}

	// Enclosing self-match and miss, plus As non-matching check.
	if _, selfParam, selfOK := dmlast.Enclosing[dmlast.ParamDecl](
		condParamCur,
	); !selfOK || selfParam.Name().Name() != "conditional_p" {
		t.Fatalf("expected Enclosing self-match for ParamDecl")
	}
	if _, _, missOK := dmlast.Enclosing[dmlast.SwitchStmt](
		condParamCur,
	); missOK {
		t.Fatal("expected Enclosing[SwitchStmt] miss on ParamDecl")
	}
	if _, isSwitch := dmlast.As[dmlast.SwitchStmt](condParamCur); isSwitch {
		t.Fatal("expected As[SwitchStmt] on ParamDecl to return false")
	}

	// Verify zero-value Inspector/Cursor, unimplemented interface, and concrete
	// struct wrapper safety on generic helpers.
	type unimplNode interface {
		dmlast.Node
		unimplMarker()
	}
	type concreteWrapper struct {
		dmlast.Node
	}
	var emptyCur dmlast.Cursor
	for range dmlast.Preorder[dmlast.Node](nil) {
		t.Fatal("expected nil Inspector Preorder to yield nothing")
	}
	for range dmlast.Preorder[dmlast.Node](dmlast.NewInspector(nil)) {
		t.Fatal("expected empty Inspector Preorder to yield nothing")
	}
	for range dmlast.Preorder[unimplNode](in) {
		t.Fatal("expected unimplemented interface Preorder to yield nothing")
	}
	for range dmlast.Preorder[concreteWrapper](in) {
		t.Fatal("expected concrete struct Preorder to yield nothing")
	}
	for range dmlast.PreorderCursors[concreteWrapper](in.Root()) {
		t.Fatal("expected concrete struct PreorderCursors to yield nothing")
	}
	if _, _, ok := dmlast.Enclosing[concreteWrapper](condParamCur); ok {
		t.Fatal("expected concrete struct Enclosing to return false")
	}
	for range dmlast.PreorderCursors[dmlast.Node](emptyCur) {
		t.Fatal("expected zero Cursor PreorderCursors to yield nothing")
	}
	if _, ok := dmlast.As[dmlast.Ident](emptyCur); ok {
		t.Fatal("expected As on zero Cursor to return false")
	}
}

func TestSiblingInterfacesAreDistinct(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"typedef struct s { int a; } s_t;",
		"typedef union u { int b; } u_t;",
		"typedef int *ptr_t;",
		"typedef int vect vec_t;",
		"method m(int x) {",
		"    local int arr[2] = [1, 2];",
		"    local (int u, int v) = (1, 2);",
		"    for (;;) { break; continue; }",
		"}",
	}, "\n") + "\n"

	f := dmlast.ParseString("distinct.dml", code, dmlast.ParseFull)
	if f.HasSyntaxErrors() {
		t.Fatalf("unexpected syntax errors: %+v", f.Diagnostics())
	}
	in := dmlast.NewInspector(f)

	var structs, unions, ptrs, vects, arrLits, tupLits, breaks, conts int
	for n := range dmlast.Preorder[dmlast.Node](in) {
		switch n.(type) {
		case dmlast.StructType:
			structs++
		case dmlast.UnionType:
			unions++
		case dmlast.PointerType:
			ptrs++
		case dmlast.VectType:
			vects++
		case dmlast.ArrayLit:
			arrLits++
		case dmlast.TupleLit:
			tupLits++
		case dmlast.BreakStmt:
			breaks++
		case dmlast.ContinueStmt:
			conts++
		}
	}
	if structs != 1 || unions != 1 || ptrs != 1 || vects != 1 ||
		arrLits != 1 || tupLits != 1 || breaks != 1 || conts != 1 {
		t.Fatalf(
			"unexpected distinct node counts: s=%d u=%d p=%d v=%d al=%d tl=%d b=%d c=%d",
			structs,
			unions,
			ptrs,
			vects,
			arrLits,
			tupLits,
			breaks,
			conts,
		)
	}
}
