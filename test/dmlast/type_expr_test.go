// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestCdeclTypesAndFormatting(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"typedef const int *cptr_t;",
		"typedef int **const ptrconst_t;",
		"typedef struct tag_s {",
		"    uint32 arr[16];",
		"    unsigned bare_u;",
		"    signed int s_i;",
		"    const char *name;",
		"    typeof(1) to_field;",
		"    bitfields 8 { uint4 hi @ [7:4]; uint4 lo @ [3:0]; } bf;",
		"    layout \"little-endian\" { uint32 word; } lay;",
		"} s_t;",
		"extern void ext_fn(int a);",
		"extern void (*fn_ptr)(int x, ...);",
		"hook(int, bool) h[2];",
		"template t { param seq: sequence(t); }",
		"method m(const int x, hook(int) h, inline y) -> (foo_t *out) {}",
	}, "\n") + "\n"

	f := dmlast.ParseString("types.dml", code, dmlast.ParseFull)
	if f.HasSyntaxErrors {
		t.Fatalf("unexpected syntax errors: %+v", f.Diagnostics)
	}

	typedefs := make(map[string]*dmlast.TypedefDecl)
	externs := make(map[string]*dmlast.ExternDecl)
	var hk *dmlast.HookDecl
	var param *dmlast.ParamDecl
	var meth *dmlast.MethodDecl

	dmlast.Inspect(f, func(n dmlast.Node) bool {
		switch node := n.(type) {
		case *dmlast.TypedefDecl:
			if node.Var != nil && node.Var.Name != nil {
				typedefs[node.Var.Name.Name] = node
			}
		case *dmlast.ExternDecl:
			if node.Var != nil && node.Var.Name != nil {
				externs[node.Var.Name.Name] = node
			}
		case *dmlast.HookDecl:
			hk = node
		case *dmlast.ParamDecl:
			param = node
		case *dmlast.MethodDecl:
			meth = node
		}
		return true
	})

	if got := dmlast.FormatType(
		typedefs["cptr_t"].Var.Type,
	); got != "const int*" {
		t.Errorf("cptr_t = %q, want const int*", got)
	}
	if got := dmlast.FormatType(
		typedefs["ptrconst_t"].Var.Type,
	); got != "int**const" {
		t.Errorf("ptrconst_t = %q, want int**const", got)
	}
	if !typedefs["ptrconst_t"].Var.IsConst {
		t.Error("expected ptrconst_t IsConst == true")
	}

	sType := typedefs["s_t"].Var.Type
	if !dmlast.IsCompositeType(sType) {
		t.Fatal("expected s_t to be composite")
	}
	members := dmlast.CompositeMembers(sType)
	wantFields := map[string]string{
		"arr":      "uint32[16]",
		"bare_u":   "unsigned",
		"s_i":      "signed int",
		"name":     "const char*",
		"to_field": "typeof",
		"bf":       "bitfields",
		"lay":      "layout",
	}
	gotFields := make(map[string]string)
	for _, fv := range members {
		if fv.Name != nil {
			gotFields[fv.Name.Name] = dmlast.FormatFieldType(fv.Type)
		}
	}
	for name, want := range wantFields {
		if gotFields[name] != want {
			t.Errorf("field %s = %q, want %q", name, gotFields[name], want)
		}
	}

	extFn := externs["ext_fn"]
	if extFn == nil || !extFn.Var.IsFunc {
		t.Fatalf("expected direct function ExternDecl, got %+v", extFn)
	}
	extFnPtr := externs["fn_ptr"]
	if extFnPtr == nil || extFnPtr.Var == nil {
		t.Fatalf("expected fn_ptr ExternDecl")
	}
	pt, ok := extFnPtr.Var.Type.(*dmlast.PointerType)
	if !ok {
		t.Fatalf("expected PointerType for fn_ptr, got %T", extFnPtr.Var.Type)
	}
	ft, ok := pt.Elem.(*dmlast.FuncType)
	if !ok || !ft.Variadic || len(ft.Params) != 1 {
		t.Fatalf(
			"expected variadic FuncType inside PointerType, got %+v",
			pt.Elem,
		)
	}
	if hk == nil || len(hk.Params) != 2 || len(hk.Dims) != 1 {
		t.Fatalf("unexpected HookDecl: %+v", hk)
	}
	if param == nil || dmlast.FormatType(param.Type) != "sequence(t)" {
		t.Fatalf("unexpected sequence param: %+v", param)
	}
	if meth == nil || len(meth.Params) != 3 || len(meth.Results) != 1 {
		t.Fatalf("unexpected MethodDecl: %+v", meth)
	}
	if !meth.Params[2].IsInline || meth.Params[2].Name.Name != "y" {
		t.Fatalf("expected inline param y, got %+v", meth.Params[2])
	}
	if got := dmlast.FormatType(meth.Params[1].Type); got != "hook(int)" {
		t.Errorf("hook param type = %q, want hook(int)", got)
	}
}

func TestFormatTypeEdgeCases(t *testing.T) {
	intType := &dmlast.NamedType{Name: &dmlast.Ident{Name: "int"}}
	cases := []struct {
		name      string
		typ       dmlast.TypeExpr
		want      string
		wantField string
	}{
		{
			name:      "nil",
			typ:       nil,
			want:      "",
			wantField: "",
		},
		{
			name:      "empty named type",
			typ:       &dmlast.NamedType{},
			want:      "",
			wantField: "",
		},
		{
			name:      "const nil",
			typ:       &dmlast.QualifiedType{Const: true},
			want:      "const",
			wantField: "const",
		},
		{
			name:      "non-const qualifier",
			typ:       &dmlast.QualifiedType{Const: false, Elem: intType},
			want:      "int",
			wantField: "int",
		},
		{
			name:      "bare vect",
			typ:       &dmlast.VectType{},
			want:      "vect",
			wantField: "vect",
		},
		{
			name:      "int vect",
			typ:       &dmlast.VectType{Elem: intType},
			want:      "int vect",
			wantField: "int vect",
		},
		{
			name: "const int vect",
			typ: &dmlast.QualifiedType{
				Const: true,
				Elem:  &dmlast.VectType{Elem: intType},
			},
			want:      "int vectconst",
			wantField: "int vectconst",
		},
		{
			name:      "unnamed struct",
			typ:       &dmlast.StructType{},
			want:      "struct",
			wantField: "struct",
		},
		{
			name:      "tagged union",
			typ:       &dmlast.UnionType{Tag: &dmlast.Ident{Name: "u"}},
			want:      "union u",
			wantField: "union u",
		},
		{
			name:      "unnamed union",
			typ:       &dmlast.UnionType{},
			want:      "union",
			wantField: "union",
		},
		{
			name:      "bare sequence",
			typ:       &dmlast.SequenceType{},
			want:      "sequence",
			wantField: "sequence",
		},
		{
			name: "array",
			typ: &dmlast.ArrayType{
				Elem:    intType,
				LenText: "4",
			},
			want:      "int",
			wantField: "int[4]",
		},
		{
			name: "pointer to tagged struct",
			typ: &dmlast.PointerType{
				Elem: &dmlast.StructType{Tag: &dmlast.Ident{Name: "s"}},
			},
			want:      "struct s*",
			wantField: "struct s",
		},
		{
			name: "hook with mixed params",
			typ: &dmlast.HookType{
				Params: []*dmlast.FieldVar{
					nil,
					{Type: &dmlast.NamedType{}},
					{Type: intType, Name: &dmlast.Ident{Name: "_"}},
					{Type: intType, Name: &dmlast.Ident{Name: "a"}},
					{Name: &dmlast.Ident{Name: "b"}},
				},
			},
			want:      "hook(int, int a, b)",
			wantField: "hook(int, int a, b)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := dmlast.FormatType(tc.typ); got != tc.want {
				t.Errorf("FormatType() = %q, want %q", got, tc.want)
			}
			if got := dmlast.FormatFieldType(tc.typ); got != tc.wantField {
				t.Errorf(
					"FormatFieldType() = %q, want %q",
					got,
					tc.wantField,
				)
			}
		})
	}
}
