// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast_test

import (
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

func TestExpressionsAndStatementsLowering(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"template t {}",
		"method test_expr(int x) {",
		"    local int a = (x > 0) ? (x + 1) * 2 : -x;",
		"    local uint32 b = cast(a, uint32)[7:0, le];",
		"    local const char *s = stringify(x);",
		"    local size_t sz = sizeoftype(struct s);",
		"    local int *p = new int;",
		"    local uint8 arr[2] = [1, 2];",
		"    local struct { int f; } st = { .f = 3 };",
		"    local (int u, int v) = (1, 2);",
		"    (u, v) = (3, 4);",
		"    a += b[0];",
		"    this.default.template;",
		"    foreach item in (each t in (dev)) { continue; }",
		"    select it in (arr) where (true) { break; } else { throw; }",
		"    after 10 cycles: test_expr(0);",
		"    after: test_expr(0);",
		"    log info, 1, 0: \"val=%d\", a;",
		"    assert true;",
		"    delete p;",
		"}",
	}, "\n") + "\n"

	f := dmlast.ParseString("exprs.dml", code, dmlast.ParseFull)
	if f.HasSyntaxErrors() {
		t.Fatalf("unexpected syntax errors: %+v", f.Diagnostics())
	}

	seen := make(map[string]bool)
	dmlast.Inspect(f, func(n dmlast.Node) bool {
		switch node := n.(type) {
		case dmlast.BadNode:
			t.Errorf("unexpected bad node %T", node)
		case dmlast.TernaryExpr:
			seen["TernaryExpr"] = true
		case dmlast.BinaryExpr:
			seen["BinaryExpr"] = true
		case dmlast.UnaryExpr:
			seen["UnaryExpr"] = true
		case dmlast.CastExpr:
			seen["CastExpr"] = true
		case dmlast.BitSliceExpr:
			seen["BitSliceExpr"] = true
		case dmlast.StringifyExpr:
			seen["StringifyExpr"] = true
		case dmlast.SizeofTypeExpr:
			seen["SizeofTypeExpr"] = true
		case dmlast.NewExpr:
			seen["NewExpr"] = true
		case dmlast.ArrayLit:
			seen["ArrayLit"] = true
		case dmlast.CompoundLit:
			seen["CompoundLit"] = true
		case dmlast.DesignatedInit:
			seen["DesignatedInit"] = true
		case dmlast.TupleLit:
			seen["TupleLit"] = true
		case dmlast.AssignStmt:
			if node.IsTuple() {
				seen["TupleAssignStmt"] = true
			}
		case dmlast.AssignOpStmt:
			seen["AssignOpStmt"] = true
		case dmlast.IndexExpr:
			seen["IndexExpr"] = true
		case dmlast.MemberExpr:
			seen["MemberExpr"] = true
		case dmlast.EachExpr:
			seen["EachExpr"] = true
		case dmlast.ForeachStmt:
			seen["ForeachStmt"] = true
		case dmlast.SelectStmt:
			seen["SelectStmt"] = true
		case dmlast.AfterStmt:
			seen["AfterStmt"] = true
			if node.Delay() == nil && node.UnitSpan() != dmlast.InvalidSpan {
				t.Errorf(
					"expected InvalidSpan for unit-less AfterStmt, got %+v",
					node.UnitSpan(),
				)
			}
		case dmlast.NamedType:
			if node.Sign() == "" && node.SignSpan() != dmlast.InvalidSpan {
				t.Errorf(
					"expected InvalidSpan for unsigned-less NamedType, got %+v",
					node.SignSpan(),
				)
			}
		case dmlast.LogStmt:
			seen["LogStmt"] = true
		case dmlast.AssertStmt:
			seen["AssertStmt"] = true
		case dmlast.DeleteStmt:
			seen["DeleteStmt"] = true
		}
		return true
	})

	required := []string{
		"TernaryExpr", "BinaryExpr", "UnaryExpr", "CastExpr", "BitSliceExpr",
		"StringifyExpr", "SizeofTypeExpr", "NewExpr", "ArrayLit", "CompoundLit",
		"DesignatedInit", "TupleLit", "TupleAssignStmt", "AssignOpStmt",
		"IndexExpr", "MemberExpr", "EachExpr", "ForeachStmt", "SelectStmt",
		"AfterStmt", "LogStmt", "AssertStmt", "DeleteStmt",
	}
	for _, k := range required {
		if !seen[k] {
			t.Errorf("expected AST node %s to be lowered", k)
		}
	}
}

func TestSyntaxErrorResilience_AllModes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name          string
		code          string
		expectBadDecl bool
	}{
		// --- Malformed method declarations (MethodUnified ATNInvalidAltNumber) ---
		{
			name:          "method_no_params",
			code:          "dml 1.4;\ndevice dev;\nmethod m {\n}\n",
			expectBadDecl: true,
		},
		{
			name:          "method_keyword_name",
			code:          "dml 1.4;\ndevice dev;\nmethod stringify;\n",
			expectBadDecl: true,
		},
		{
			name:          "method_empty_semi",
			code:          "dml 1.4;\ndevice dev;\nmethod;\n",
			expectBadDecl: true,
		},
		{
			name:          "method_shared_semi",
			code:          "dml 1.4;\ndevice dev;\nshared method;\n",
			expectBadDecl: true,
		},
		{
			name:          "method_unclosed_param",
			code:          "dml 1.4;\ndevice dev;\nmethod foo(int x;\n",
			expectBadDecl: true,
		},
		{
			name:          "method_bad_param_literal",
			code:          "dml 1.4;\ndevice dev;\nmethod foo(123) {}\n",
			expectBadDecl: true,
		},
		{
			name:          "method_bad_return_type",
			code:          "dml 1.4;\ndevice dev;\nmethod foo() -> bad {}\n",
			expectBadDecl: true,
		},
		{
			name: "method_malformed_in_bank",
			code: "dml 1.4;\ndevice dev;\nbank b {\n" +
				"    method m {}\n" +
				"    register r size 4;\n" +
				"}\n",
			expectBadDecl: true,
		},
		{
			name: "method_malformed_in_template",
			code: "dml 1.4;\ntemplate t {\n" +
				"    method m {}\n" +
				"    param p = 1;\n" +
				"}\n",
			expectBadDecl: true,
		},
		{
			name: "method_malformed_in_ineach",
			code: "dml 1.4;\nin each t {\n" +
				"    method stringify;\n" +
				"    param p = 1;\n" +
				"}\n",
			expectBadDecl: true,
		},
		{
			name: "method_malformed_in_hash_if",
			code: "dml 1.4;\n#if (1) {\n" +
				"    method m {}\n" +
				"} #else {\n" +
				"    method n {}\n" +
				"}\n",
			expectBadDecl: true,
		},

		// --- Empty, whitespace, comments, headers ---
		{
			name: "empty_file",
			code: "",
		},
		{
			name: "comments_only",
			code: "// leading comment\n/* block comment */\n",
		},
		{
			name: "dml_missing_version",
			code: "dml;\ndevice d;\n",
		},
		{
			name: "dml_missing_semi",
			code: "dml 1.4\ndevice d;\n",
		},
		{
			name: "dml12_missing_semi_with_bad_method",
			code: "dml 1.2\ndevice d;\nmethod m {}\n",
		},
		{
			name: "dml12_valid_header_with_garbage",
			code: "dml 1.2;\ndevice legacy;\n$invalid;\n",
		},
		{
			name: "provisional_device_bitorder_broken",
			code: "dml 1.4;\nprovisional;\ndevice;\nbitorder;\n",
		},
		{
			name: "provisional_trailing_comma",
			code: "dml 1.4;\nprovisional (a, );\ndevice 123;\nbitorder xyz;\n",
		},

		// --- Broken top-level & object declarations ---
		{
			name: "anon_bank_and_old_arrays",
			code: "dml 1.4;\nbank {}\nbank b[2];\nbank c[j in 0..1];\n",
		},
		{
			name: "register_field_broken_specs",
			code: "dml 1.4;\nbank b {\n" +
				"    register r size ;\n" +
				"    register r2 @ ;\n" +
				"    field f @ [;];\n" +
				"}\n",
		},
		{
			name: "template_ineach_is_broken",
			code: "dml 1.4;\ntemplate {}\nin each {}\nin each (a, ) { param p = 1; }\nis ;\n",
		},
		{
			name: "param_constant_loggroup_hook_broken",
			code: "dml 1.4;\nparam;\nparam signed;\nparam this;\n" +
				"param p = ;\nparam q : ;\nparam r : sequence(const int);\n" +
				"constant;\nconstant C = ;\nloggroup;\nhook() ;\nhook(int ;) h;\n",
		},
		{
			name: "typedef_extern_session_broken",
			code: "dml 1.4;\ntypedef ;\ntypedef struct { ; } s;\n" +
				"typedef union { int } u;\ntypedef layout \"le\" { ; } l;\n" +
				"typedef bitfields { uint4 a @ [3:0]; } bf;\n" +
				"extern ;\nextern typedef ;\nsession ;\n" +
				"session (int a, ) = 1;\nsession unsigned ;\n",
		},
		{
			name: "import_export_ccode_broken",
			code: "dml 1.4;\nimport ;\nimport \"unterminated;\nexport ;\n" +
				"header %{ unclosed\n",
		},
		{
			name: "toplevel_if_else_errors",
			code: "dml 1.4;\nif (false) {}\nelse {}\nelse param p = 1;\n",
		},

		// --- Broken #if conditions & postfix/unary/literal expressions ---
		{
			name: "hash_if_broken_conditions",
			code: "dml 1.4;\n" +
				"#if () { import \"a.dml\"; }\n" +
				"#if (a = b) { param p = 1; }\n" +
				"#if (.foo) { param q = 2; }\n" +
				"#if (a.) { param r = 3; }\n" +
				"#if (1 + ) { param s = 4; }\n" +
				"#if (a ? : b) { param t = 5; }\n",
		},
		{
			name: "object_hash_if_broken_conditions",
			code: "dml 1.4;\nbank b {\n" +
				"    #if (.foo) { register r1; }\n" +
				"    #else #if (a.) { register r2; }\n" +
				"    #else { register r3; }\n" +
				"}\n",
		},
		{
			name: "method_body_broken_expressions",
			code: "dml 1.4;\nmethod m() {\n" +
				"    local int a = .foo;\n" +
				"    local int b = x.;\n" +
				"    local int c = [1, ];\n" +
				"    local int d = cast(1, );\n" +
				"    local int e = typeof(x).y;\n" +
				"    local typeof(.foo) f;\n" +
				"    local int g = new int[;\n" +
				"    local int h = (a ? : b);\n" +
				"}\n",
		},
		{
			name: "method_body_broken_statements",
			code: "dml 1.4;\nmethod m() {\n" +
				"    $y;\n" +
				"    #/**/if (false) ;\n" +
				"    foo: ;\n" +
				"    after (1.0) call m();\n" +
				"    switch (x) { case 1: #foreach i in ([y]) { case 2: ; } }\n" +
				"    for (;;) ;\n" +
				"    try { }\n" +
				"    log ;\n" +
				"    after : ;\n" +
				"    (a, ) = ;\n" +
				"    a += ;\n" +
				"}\n",
		},
		{
			name: "garbage_and_unclosed_utf8",
			code: "@@@ ### $$$ %%%\n" +
				"dml 1.4;\nmethod m() {\n    /* 🔥🔥 */ \"😀\";\n",
		},
	}

	modes := []struct {
		name string
		mode dmlast.ParseMode
	}{
		{"ParseFull", dmlast.ParseFull},
		{"ParseDeclsOnly", dmlast.ParseDeclsOnly},
		{"ParseImportsOnly", dmlast.ParseImportsOnly},
	}

	for _, tc := range cases {
		for _, m := range modes {
			t.Run(tc.name+"/"+m.name, func(t *testing.T) {
				t.Parallel()
				f := dmlast.ParseString("broken.dml", tc.code, m.mode)
				expectBad := tc.expectBadDecl &&
					m.mode != dmlast.ParseImportsOnly
				exerciseFileAPIs(t, f, expectBad)
			})
		}
	}
}

func TestSyntaxError_PreservesSurroundingDecls(t *testing.T) {
	code := strings.Join([]string{
		"dml 1.4;",
		"device my_dev;",
		"param before = 1;",
		"method broken {}",
		"param after = 2;",
	}, "\n") + "\n"

	f := dmlast.ParseString("mixed.dml", code, dmlast.ParseDeclsOnly)
	if !f.HasSyntaxErrors() {
		t.Fatal("expected HasSyntaxErrors() == true")
	}
	assertNoTypedNilNodes(t, f)

	var paramNames []string
	var badDecls int
	for _, d := range f.Decls() {
		switch node := d.(type) {
		case dmlast.ParamDecl:
			if node.Name() != nil {
				paramNames = append(paramNames, node.Name().Name())
			}
		case dmlast.BadDecl:
			badDecls++
		}
	}
	if badDecls == 0 {
		t.Fatal("expected dmlast.BadDecl for malformed method")
	}
	if len(paramNames) < 1 || paramNames[0] != "before" {
		t.Fatalf("expected 'before' param to be preserved, got %v", paramNames)
	}
}
