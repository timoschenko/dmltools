// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package test_dmlex

import (
	"errors"
	"strings"
	"testing"

	"github.com/timoschenko/dmltools/pkg/dmlex"

	"github.com/antlr4-go/antlr/v4"
)

type syntaxErrorTestCase struct {
	name     string
	code     string
	dmlcTip  string
	expected []dmlex.SyntaxErrorInfo
	masked   Masked
}

func syntaxErr(
	line, col int,
	symbol, msg string,
) dmlex.SyntaxErrorInfo {
	return dmlex.NewSyntaxErrorInfo(
		"test.dml",
		line,
		col,
		1,
		symbol,
		msg,
		dmlex.ESYNTAX,
	)
}

func syntaxErrorsEqual(actual, expected []dmlex.SyntaxErrorInfo) bool {
	if len(expected) == 0 || len(actual) != len(expected) {
		return false
	}
	for i := range expected {
		if actual[i].Line() != expected[i].Line() ||
			actual[i].Column() != expected[i].Column() ||
			actual[i].Symbol() != expected[i].Symbol() ||
			actual[i].Message() != expected[i].Message() {
			return false
		}
	}
	return true
}

func runSyntaxErrorTestCase(t *testing.T, tc *syntaxErrorTestCase) {
	t.Helper()

	code := tc.code
	if !strings.HasPrefix(code, "dml 1.4;") {
		code = "dml 1.4;\ndevice test;\n" + code
	}

	inputStream := antlr.NewInputStream(code)
	errorListener := dmlex.NewErrorListener("test.dml", 0)
	file := dmlex.ParseStream(inputStream, errorListener)
	_ = file.Parser.Dml()

	actual := errorListener.Errors

	if tc.masked != nil {
		if errors.Is(tc.masked, ErrMaskUnformattedSyntaxError) {
			if len(tc.expected) == 0 {
				t.Fatalf(
					"test case %q uses ErrMaskUnformattedSyntaxError "+
						"with empty expected errors",
					tc.name,
				)
			}
			if syntaxErrorsEqual(actual, tc.expected) {
				t.Fatalf(
					"test case %q produced expected human-readable "+
						"syntax error(s) but is still masked (%v). "+
						"Remove the mask",
					tc.name,
					tc.masked,
				)
			}
			if len(actual) == 0 {
				t.Fatalf(
					"test case %q expected raw syntax error under mask "+
						"(%v), but parsed without errors (dmlc tip: %s)",
					tc.name,
					tc.masked,
					tc.dmlcTip,
				)
			}
			t.Skipf(
				"masked (%v) | dmlc tip: %s | current actual: %+v | "+
					"target expected: %+v",
				tc.masked,
				tc.dmlcTip,
				actual,
				tc.expected,
			)
			return
		}

		if len(actual) > 0 {
			t.Fatalf(
				"test case %q produced syntax error(s) %+v but is still "+
					"masked (%v). Remove or update the mask",
				tc.name,
				actual,
				tc.masked,
			)
		}
		t.Skipf("masked (%v) | dmlc tip: %s", tc.masked, tc.dmlcTip)
		return
	}

	if len(actual) != len(tc.expected) {
		t.Fatalf(
			"expected %d syntax error(s), got %d\ndmlc tip: %s\n"+
				"expected: %+v\nactual:   %+v",
			len(tc.expected),
			len(actual),
			tc.dmlcTip,
			tc.expected,
			actual,
		)
	}

	for i := range tc.expected {
		exp := tc.expected[i]
		act := actual[i]
		if act.Line() != exp.Line() || act.Column() != exp.Column() ||
			act.Symbol() != exp.Symbol() || act.Message() != exp.Message() {
			t.Errorf(
				"error[%d] mismatch (dmlc tip: %s)\n"+
					"expected: Line=%d Column=%d Symbol=%q Msg=%q\n"+
					"actual:   Line=%d Column=%d Symbol=%q Msg=%q",
				i,
				tc.dmlcTip,
				exp.Line(), exp.Column(), exp.Symbol(), exp.Message(),
				act.Line(), act.Column(), act.Symbol(), act.Message(),
			)
		}
	}
}

func TestDml14ESyntax(t *testing.T) {
	t.Parallel()

	testCases := []syntaxErrorTestCase{
		// --- Active (unmasked) syntax error test cases ---
		{
			name: "T_ESYNTAX_dollar",
			code: "method x() {\n" +
				"    $y;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '$': illegal character",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(4, 5, "", "token recognition error at: '$'"),
			},
		},
		{
			name: "T_ESYNTAX_hash_comment",
			code: "method init() {\n" +
				"    #/**/if (false) ;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '#': illegal character",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(4, 5, "", "token recognition error at: '#/'"),
				syntaxErr(4, 9, "/", "syntax error at '**/'"),
			},
		},
		{
			name: "T_ESYNTAX_label",
			code: "method init() {\n" +
				"    foo: ;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at ':'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(4, 8, ":", "syntax error at 'foo:'"),
			},
		},
		{
			name: "T_ESYNTAX_old_after",
			code: "method m() {\n" +
				"    after (1.0)\n" +
				"        call\n" +
				"        m();\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'call'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(5, 9, "call", "missing ':' at 'call'"),
				syntaxErr(6, 9, "m", "missing ';' at 'm'"),
			},
		},
		{
			name: "T_ESYNTAX_old_assign",
			code: "method init() {\n" +
				"    if (a = b) ;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '='",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					11,
					"=",
					"syntax error at '=' assign is not allowed "+
						"inside condition",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '=' expecting ')'",
			),
		},
		{
			name: "T_ESYNTAX_old_assignop",
			code: "method init() {\n" +
				"    if (a += b) ;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '+='",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					11,
					"+=",
					"syntax error at '+=' assign is not allowed "+
						"inside condition",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '+=' expecting ')'",
			),
		},

		// --- Raw ANTLR error messages awaiting pkg/dmlex formatting ---
		{
			name:    "T_ESYNTAX_int_int",
			code:    "data int int;",
			dmlcTip: "error ESYNTAX: syntax error at 'data'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					1,
					"data",
					"syntax error at 'data' expecting <declaration>",
				),
			},
		},
		{
			name:    "T_ESYNTAX_old_anon_bank",
			code:    "bank {\n}",
			dmlcTip: "error ESYNTAX: syntax error at '{'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					6,
					"{",
					"syntax error at '{' expecting <identifier>",
				),
			},
		},
		{
			name:    "T_ESYNTAX_old_array_1",
			code:    "bank b[2];",
			dmlcTip: "error ESYNTAX: syntax error at '2'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					8,
					"2",
					"syntax error at '2' expecting <identifier>",
				),
			},
		},
		{
			name:    "T_ESYNTAX_old_array_2",
			code:    "bank b[j in 0..1];",
			dmlcTip: "error ESYNTAX: syntax error at 'in'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(3, 10, "in", "syntax error at 'in' expecting '<'"),
			},
		},
		{
			name: "T_ESYNTAX_old_call_noargs",
			code: "method m() {\n" +
				"    call default;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'call': reserved word",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(4, 10, "default", "syntax error at 'call default'"),
			},
		},
		{
			name: "T_ESYNTAX_old_field",
			code: "bank b {\n" +
				"    register r {\n" +
				"        field f[2:3];\n" +
				"    }\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '2'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					5,
					17,
					"2",
					"syntax error at '2' expecting <identifier>",
				),
			},
		},
		{
			name:    "T_ESYNTAX_old_method_noparams",
			code:    "method m {\n}",
			dmlcTip: "error ESYNTAX: syntax error at '{'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(3, 10, "{", "syntax error at 'method m {'"),
			},
		},
		{
			name:    "T_ESYNTAX_old_parameter",
			code:    "parameter x;",
			dmlcTip: "error ESYNTAX: syntax error at 'parameter'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					1,
					"parameter",
					"syntax error at 'parameter' expecting <declaration>",
				),
			},
		},
		{
			name:    "T_ESYNTAX_signed",
			code:    "param signed;",
			dmlcTip: "error ESYNTAX: syntax error at 'signed'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					7,
					"signed",
					"syntax error at 'signed' expecting <identifier>",
				),
			},
		},
		{
			name:    "T_ESYNTAX_stringify",
			code:    "method stringify;",
			dmlcTip: "error ESYNTAX: syntax error at 'stringify'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					8,
					"stringify",
					"syntax error at 'method stringify'",
				),
			},
		},
		{
			name: "T_ESYNTAX_struct",
			code: "struct x {\n" +
				"    int i;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'struct'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					1,
					"struct",
					"syntax error at 'struct' expecting <declaration>",
				),
			},
		},
		{
			name: "T_ESYNTAX_switch_nested_case",
			code: "method init() {\n" +
				"    switch (x) {\n" +
				"    case 4:\n" +
				"    #foreach x in ([y]) {\n" + // FIXME: <<-- should be OK
				"        case y:\n" + // <<-- here should be only one syntax error
				"            ;\n" +
				"    }\n" +
				"    }\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'case'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					7,
					9,
					"case",
					"extraneous input 'case' expecting "+
						"{<statement>, '}'}",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"switch recovery emits cascading errors at #foreach, ':', and '}'",
			),
		},
		{
			name: "T_ESYNTAX_switch_noncompound",
			code: "method init() {\n" +
				"    switch (x)\n" +
				"        while(true) {\n" +
				"        case 4: ;\n" +
				"        }\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'while'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					5,
					9,
					"while",
					"syntax error at 'while' expecting '{'",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"switch recovery emits cascading errors at 'case' and ':'",
			),
		},
		{
			name:    "T_ESYNTAX_this",
			code:    "param this;",
			dmlcTip: "error ESYNTAX: syntax error at 'this'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					7,
					"this",
					"syntax error at 'this' expecting <identifier>",
				),
			},
		},
		{
			name:    "T_ESYNTAX_zero",
			code:    "group g[0];",
			dmlcTip: "error ESYNTAX: syntax error at '0'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					9,
					"0",
					"syntax error at '0' expecting <identifier>",
				),
			},
		},
		{
			name: "T_explicit_param_decls_ESYNTAX",
			code: "dml 1.4;\n" +
				"provisional explicit_param_decls;\n" +
				"device test;\n" +
				"param p:;",
			dmlcTip: "error ESYNTAX: syntax error at ';'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(4, 9, ";", "syntax error at ';' expecting <type>"),
			},
		},
		{
			name: "T_ESYNTAX_toplevel_if",
			code: "if (false) {\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'if': " +
				"invalid 'if', use '#if' in object context",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					1,
					"if",
					"syntax error at 'if' invalid 'if', use '#if' "+
						"in object context",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input 'if' expecting <EOF>",
			),
		},
		{
			name: "T_ESYNTAX_toplevel_else",
			code: "else {\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'else': " +
				"invalid 'else', use '#else'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					1,
					"else",
					"syntax error at 'else' invalid 'else', use '#else'",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input 'else' expecting <EOF>",
			),
		},

		// --- Masked grammar simplification cases ---
		{
			name:    "T_ESYNTAX_async",
			code:    "param async;",
			dmlcTip: "error ESYNTAX: syntax error at 'async': reserved word",
			masked: MaskGrammarSimplification(
				"dml.g4 permits 'async' in ident rule",
			),
		},
		{
			name:    "T_ESYNTAX_await",
			code:    "param await;",
			dmlcTip: "error ESYNTAX: syntax error at 'await': reserved word",
			masked: MaskGrammarSimplification(
				"dml.g4 permits 'await' in ident rule",
			),
		},
		{
			name:    "T_ESYNTAX_with",
			code:    "param with;",
			dmlcTip: "error ESYNTAX: syntax error at 'with': reserved word",
			masked: MaskGrammarSimplification(
				"dml.g4 permits 'with' in ident rule",
			),
		},
		{
			name: "T_ESYNTAX_hash_else3",
			code: "method init() {\n" +
				"    #if (false) ;\n" +
				"    #else3 ;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '#else3': illegal # symbol",
			masked: MaskGrammarSimplification(
				"dml.g4 lexes '#else3' as HASH_ELSE ('#else') + " +
					"INTEGER_LITERAL ('3')",
			),
		},
		{
			name: "T_ESYNTAX_old_log_type",
			code: "method init() {\n" +
				"    log \"info\": \"\";\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'b'info''",
			masked: MaskGrammarSimplification(
				"dml.g4 permits utf8_sconst in logKind rule",
			),
		},
		{
			name: "T_ESYNTAX_goto",
			code: "method init() {\n" +
				"    goto foo;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'goto': " +
				"goto statements are not yet implemented in DML 1.4",
			masked: MaskGrammarSimplification(
				"dml.g4 parses gotoStatement in statement rule",
			),
		},

		// --- Masked provisional feature gating cases ---
		{
			name:    "T_explicit_object_extensions_ESYNTAX",
			code:    "in group g {}",
			dmlcTip: "error ESYNTAX: syntax error at 'in'",
			masked: MaskProvisionalFeature(
				"dml.g4 parses 'in' object extensions without checking " +
					"provisional explicit_object_extensions",
			),
		},
		{
			name:    "T_ESYNTAX_param_walrus_without_provisional",
			code:    "param walrus := 3;",
			dmlcTip: "error ESYNTAX: syntax error at ':': expected '=' or 'default'",
			masked: MaskProvisionalFeature(
				"dml.g4 parses ':=' param without checking " +
					"provisional explicit_param_decls",
			),
		},
		{
			name:    "T_ESYNTAX_param_walrus_default_without_provisional",
			code:    "param walrus_default :default 3;",
			dmlcTip: "error ESYNTAX: syntax error at ':': expected '=' or 'default'",
			masked: MaskProvisionalFeature(
				"dml.g4 parses ':default' param without checking " +
					"provisional explicit_param_decls",
			),
		},
		{
			name: "T_ESYNTAX_param_typed_assign_without_provisional",
			code: "template param_assign {\n" +
				"    param p1: int = 3;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '=': expected ;",
			masked: MaskProvisionalFeature(
				"dml.g4 parses typed param initializer '=' without checking " +
					"provisional explicit_param_decls",
			),
		},
		{
			name: "T_ESYNTAX_param_typed_default_without_provisional",
			code: "template param_assign {\n" +
				"    param p2: int default 4;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'default': expected ;",
			masked: MaskProvisionalFeature(
				"dml.g4 parses typed param initializer 'default' without " +
					"checking provisional explicit_param_decls",
			),
		},

		// --- Masked post-processing / semantic / AST check cases ---
		{
			name: "T_ESYNTAX_after_delay_not_call",
			code: "hook() h;\n" +
				"method init() {\n" +
				"    after 1 s: m;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: callback expression to " +
				"after statement must be a function application",
			masked: MaskPostProcessing(
				"dmlc validates after callback is a function application " +
					"during AST/codegen",
			),
		},
		{
			name: "T_ESYNTAX_after_hook_not_call",
			code: "hook() h;\n" +
				"method init() {\n" +
				"    after h: m;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: callback expression to " +
				"after statement must be a function application",
			masked: MaskPostProcessing(
				"dmlc validates after callback is a function application " +
					"during AST/codegen",
			),
		},
		{
			name: "T_ESYNTAX_arg_inits_inline",
			code: "inline method i(inline x) {}\n" +
				"method init() {\n" +
				"    i({3});\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '{': the argument for an " +
				"untyped parameter must be a simple expression",
			masked: MaskPostProcessing(
				"dmlc rejects initializer argument to untyped inline param " +
					"during AST/codegen",
			),
		},
		{
			name: "T_ESYNTAX_arg_inits_variadic",
			code: "extern void f(...);\n" +
				"method init() {\n" +
				"    f({3});\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '{': variadic arguments " +
				"must be simple expressions",
			masked: MaskPostProcessing(
				"dmlc rejects initializer argument to variadic extern func " +
					"during AST/codegen",
			),
		},
		{
			name: "T_ESYNTAX_hook_named_param",
			code: "hook(int i) h1;\n" +
				"hook(int (*f)(void *aux)) h2;\n" +
				"hook(int array[4]) h3;",
			dmlcTip: "error ESYNTAX: syntax error at 'i'",
			masked: MaskPostProcessing(
				"dmlc enforces unnamed parameters in hook(...) via " +
					"post-parse action",
			),
		},
		{
			name:    "T_ESYNTAX_hook_legacy_array",
			code:    "hook(int) h6[2];",
			dmlcTip: "error ESYNTAX: syntax error at '['",
			masked: MaskPostProcessing(
				"dmlc rejects hook arrays in hook_decl unless internal " +
					"testing features are enabled",
			),
		},
		{
			name: "T_ESYNTAX_hook_shared_array_in_template",
			code: "template hook_array {\n" +
				"    param n = 4;\n" +
				"    shared hook() h[n];\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '['",
			masked: MaskPostProcessing(
				"dmlc rejects shared hook arrays in hook_decl unless " +
					"internal testing features are enabled",
			),
		},
		{
			name: "T_ESYNTAX_method_qualifiers_startup_with_inparams",
			code: "independent startup method m1(int i) {}\n" +
				"template t {\n" +
				"    shared independent startup method tm1(int i) {}\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: startup methods may not " +
				"have input parameters",
			masked: MaskPostProcessing(
				"dmlc validates method qualifier constraints in " +
					"method_qualifiers_check",
			),
		},
		{
			name: "T_ESYNTAX_method_qualifiers_startup_throws",
			code: "independent startup method m2() throws {}\n" +
				"template t {\n" +
				"    shared independent startup method tm2() throws {}\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: non-memoized startup " +
				"methods may not have returnvalues or be throwing",
			masked: MaskPostProcessing(
				"dmlc validates method qualifier constraints in " +
					"method_qualifiers_check",
			),
		},
		{
			name: "T_ESYNTAX_method_qualifiers_startup_returns",
			code: "independent startup method m3() -> (int) {}\n" +
				"template t {\n" +
				"    shared independent startup method tm3() -> (int) {}\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: non-memoized startup " +
				"methods may not have returnvalues or be throwing",
			masked: MaskPostProcessing(
				"dmlc validates method qualifier constraints in " +
					"method_qualifiers_check",
			),
		},
		{
			name: "T_ESYNTAX_method_qualifiers_startup_default",
			code: "independent startup method m4() default {}\n" +
				"template t {\n" +
				"    shared independent startup method tm4() default {}\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: startup methods may not " +
				"be declared 'default'",
			masked: MaskPostProcessing(
				"dmlc validates method qualifier constraints in " +
					"method_qualifiers_check",
			),
		},
		{
			name: "T_ESYNTAX_method_qualifiers_memoized_empty",
			code: "independent startup memoized method m7() {}\n" +
				"template t {\n" +
				"    shared independent startup memoized method tm7() {}\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: memoized methods must " +
				"have return values and/or be throwing",
			masked: MaskPostProcessing(
				"dmlc validates method qualifier constraints in " +
					"method_qualifiers_check",
			),
		},
		{
			name: "T_ESYNTAX_method_qualifiers_memoized_with_inparams",
			code: "independent startup memoized method m8(int i) -> (int) " +
				"{ return 1; }\n" +
				"template t {\n" +
				"    shared independent startup memoized method tm8(int i) " +
				"-> (int) { return 1; }\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: startup methods may not " +
				"have input parameters",
			masked: MaskPostProcessing(
				"dmlc validates method qualifier constraints in " +
					"method_qualifiers_check",
			),
		},
		{
			name: "T_ESYNTAX_method_qualifiers_memoized_default",
			code: "independent startup memoized method m9() -> (int) default " +
				"{ return 1; }\n" +
				"template t {\n" +
				"    shared independent startup memoized method tm9() -> (int) " +
				"default { return 1; }\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: startup methods may not " +
				"be declared 'default'",
			masked: MaskPostProcessing(
				"dmlc validates method qualifier constraints in " +
					"method_qualifiers_check",
			),
		},
		{
			name: "T_ESYNTAX_multiassign_session_scalar",
			code: "session (int s1, float s2) = 1;",
			dmlcTip: "error ESYNTAX: syntax error: wrong number of " +
				"initializers: 2 variables declared, 1 initializers specified",
			masked: MaskPostProcessing(
				"dmlc checks multi-decl initializer arity during codegen",
			),
		},
		{
			name: "T_ESYNTAX_multiassign_session_arity",
			code: "session (int s3, float s4) = (1, 2, 3);",
			dmlcTip: "error ESYNTAX: syntax error: wrong number of " +
				"initializers: 2 variables declared, 3 initializers specified",
			masked: MaskPostProcessing(
				"dmlc checks multi-decl initializer arity during codegen",
			),
		},
		{
			name: "T_ESYNTAX_multiassign_local_scalar",
			code: "method init() {\n" +
				"    local (int l1, float l2) = 1;\n" +
				"    session (int s5, float s6) = 1;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: wrong number of " +
				"initializers: 2 variables declared, 1 initializers specified",
			masked: MaskPostProcessing(
				"dmlc checks multi-decl initializer arity during codegen",
			),
		},
		{
			name: "T_ESYNTAX_multiassign_local_arity",
			code: "method init() {\n" +
				"    local (int l3, float l4) = (1, 2, 3);\n" +
				"    session (int s7, float s8) = (1, 2, 3);\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: wrong number of " +
				"initializers: 2 variables declared, 3 initializers specified",
			masked: MaskPostProcessing(
				"dmlc checks multi-decl initializer arity during codegen",
			),
		},
		{
			name: "T_ESYNTAX_multiassign_tuple_scalar",
			code: "method init() {\n" +
				"    local (int x, int y);\n" +
				"    (x, y) = 1;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '(': wrong number of " +
				"simultaneous assign targets for initializer",
			masked: MaskPostProcessing(
				"dmlc checks simultaneous assignment arity during codegen",
			),
		},
		{
			name: "T_ESYNTAX_multiassign_tuple_arity",
			code: "method init() {\n" +
				"    local (int x, int y);\n" +
				"    (x, y) = (1, 2, 3);\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '(': wrong number of " +
				"simultaneous assign targets for initializer",
			masked: MaskPostProcessing(
				"dmlc checks simultaneous assignment arity during codegen",
			),
		},
		{
			name: "T_ESYNTAX_time_unit",
			code: "method m() {\n" +
				"    after 1 invalid: m();\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'invalid': " +
				"expected time unit ('s' or 'ps' or 'cycles')",
			masked: MaskPostProcessing(
				"dmlc validates time unit identifiers in statement_delay",
			),
		},
		{
			name: "T_ESYNTAX_underscore_object_session_saved",
			code: "group _ {\n" +
				"    session int _ = 4;\n" +
				"    saved int _ = 4;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '_': can't use the " +
				"name '_' (the discard identifier) in this context",
			masked: MaskPostProcessing(
				"dmlc rejects '_' as an object/session/saved name during " +
					"post-processing",
			),
		},
		{
			name: "T_ESYNTAX_underscore_typedef_extern",
			code: "typedef int _;\n" +
				"extern typedef struct {} _;\n" +
				"extern int _;",
			dmlcTip: "error ESYNTAX: syntax error at '_': can't use the " +
				"name '_' (the discard identifier) in this context",
			masked: MaskPostProcessing(
				"dmlc rejects '_' as a typedef/extern name during " +
					"post-processing",
			),
		},
		{
			name: "T_ESYNTAX_unicode_bidi",
			code: "/*\n" +
				"\u2067bidi-rli\n" +
				"\u202ebidi-rlo\n" +
				"\u2069bidi-pdi\n" +
				"*/",
			dmlcTip: "error ESYNTAX: syntax error at '\\u2067': " +
				"Unicode BiDi character not allowed",
			masked: MaskPostProcessing(
				"dmlc checks BiDi control characters in raw source pre-pass",
			),
		},
		{
			name:    "T_ESYNTAX_method_untyped_param",
			code:    "method m0(int) {}",
			dmlcTip: "error ESYNTAX: syntax error: name omitted in parameter declaration",
			masked: MaskPostProcessing(
				"dmlc enforces named parameters in cdecl_list via post-parse " +
					"check",
			),
		},
		{
			name: "T_ESYNTAX_inline_method_without_untyped_args",
			code: "inline method m2() {}\n" +
				"inline method m3(int i) -> (int) {}",
			dmlcTip: "error ESYNTAX: syntax error at 'inline': " +
				"only use inline if there are untyped arguments",
			masked: MaskPostProcessing(
				"dmlc checks for at least one untyped param on inline methods",
			),
		},
		{
			name: "T_ESYNTAX_typed_param_in_hashif_inside_template",
			code: "template t {\n" +
				"    #if (false) {\n" +
				"        param p : int;\n" +
				"    }\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error: parameter type declaration " +
				"only permitted in top level template block",
			masked: MaskPostProcessing(
				"dmlc validates typed parameter placement in AST post-check",
			),
		},
		{
			name: "T_ESYNTAX_shared_method_in_hashif_inside_template",
			code: "template t {\n" +
				"    #if (false) {\n" +
				"        shared method m() {}\n" +
				"    }\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'shared': shared method " +
				"declaration only permitted in top level template block",
			masked: MaskPostProcessing(
				"dmlc validates shared method placement in AST post-check",
			),
		},
		{
			name: "T_ESYNTAX_typed_param_outside_template",
			code: "param p : int;",
			dmlcTip: "error ESYNTAX: syntax error at ':': parameter type " +
				"declaration only permitted in top level template block",
			masked: MaskPostProcessing(
				"dmlc validates typed parameter placement in toplevel_param",
			),
		},
		{
			name: "T_ESYNTAX_shared_method_outside_template",
			code: "shared method m() {}",
			dmlcTip: "error ESYNTAX: syntax error at 'shared': shared method " +
				"declaration only permitted in top level template block",
			masked: MaskPostProcessing(
				"dmlc validates shared method placement in bad_shared_method",
			),
		},
		{
			name: "T_ESYNTAX_int_overflow_hex",
			code: "param bigger = 0x1_0000_0000_0000_0000;",
			dmlcTip: "error ESYNTAX: syntax error at " +
				"'0x1_0000_0000_000...': too large integer constant",
			masked: MaskPostProcessing(
				"dmlc validates 64-bit integer range in lexer/rangecheck_int",
			),
		},
		{
			name: "T_ESYNTAX_int_overflow_dec",
			code: "param bigdec = 18446744073709551616;",
			dmlcTip: "error ESYNTAX: syntax error at " +
				"'18446744073709551616': too large integer constant",
			masked: MaskPostProcessing(
				"dmlc validates 64-bit integer range in lexer/rangecheck_int",
			),
		},
		{
			name: "T_ESYNTAX_int_overflow_bin",
			code: "param bigbin = " +
				"0b1_00000000_00000000_00000000_00000000_" +
				"00000000_00000000_00000000_00000000;",
			dmlcTip: "error ESYNTAX: syntax error at " +
				"'0b1_00000000_0000...': too large integer constant",
			masked: MaskPostProcessing(
				"dmlc validates 64-bit integer range in lexer/rangecheck_int",
			),
		},
		{
			name:    "T_ESYNTAX_implement_array",
			code:    "implement foo[i < 3] {}",
			dmlcTip: "error ESYNTAX: syntax error at '[': implement array not allowed",
			masked: MaskPostProcessing(
				"dmlc rejects implement arrays in object3 action",
			),
		},
		{
			name: "T_ESYNTAX_interface_array",
			code: "connect c {\n" +
				"    interface foo[i < 3];\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '[': interface array not allowed",
			masked: MaskPostProcessing(
				"dmlc rejects interface arrays in object3 action",
			),
		},
		{
			name: "T_ESYNTAX_tuple_assign_mismatch",
			code: "method init() {\n" +
				"    local int a;\n" +
				"    local int b;\n" +
				"    (a, b) = 5;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '(': wrong number of " +
				"simultaneous assign targets for initializer",
			masked: MaskPostProcessing(
				"dmlc checks simultaneous assignment arity during codegen",
			),
		},
		{
			name: "T_ESYNTAX_assign_chain_throwing",
			code: "method throwing() -> (int) throws { return 0; }\n" +
				"method init() {\n" +
				"    local int a;\n" +
				"    local int b;\n" +
				"    try {\n" +
				"        a = b = throwing();\n" +
				"    } catch {}\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '=': " +
				"assignment chain not allowed as method invocation target",
			masked: MaskPostProcessing(
				"dmlc rejects assignment chain with throwing method during " +
					"codegen",
			),
		},
		{
			name: "T_ESYNTAX_assign_chain_inline",
			code: "inline method inlined(inline i) -> (int) { return 0; }\n" +
				"method init() {\n" +
				"    local int a;\n" +
				"    local int b;\n" +
				"    a = b = inlined(0);\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '=': " +
				"assignment chain not allowed as method invocation target",
			masked: MaskPostProcessing(
				"dmlc rejects assignment chain with inline method during " +
					"codegen",
			),
		},
		{
			name: "T_ESYNTAX_coverity_pragma",
			code: "/*% COVERITY %*/",
			dmlcTip: "error ESYNTAX: syntax error: COVERITY pragma must " +
				"specify event to suppress, and optionally classification",
			masked: MaskPostProcessing(
				"dmlc validates COVERITY pragma arguments in comment pre-pass",
			),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runSyntaxErrorTestCase(t, &tc)
		})
	}
}

func TestDml14SyntaxErrorCategories(t *testing.T) {
	t.Parallel()

	testCases := []syntaxErrorTestCase{
		{
			name:    "param_missing_expression",
			code:    "param p = ;",
			dmlcTip: "error ESYNTAX: syntax error at ';'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					11,
					";",
					"syntax error at ';' expecting <expression>",
				),
			},
		},
		{
			name: "if_missing_condition_expression",
			code: "method m() {\n" +
				"    if () {}\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at ')'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					9,
					")",
					"syntax error at ')' expecting <expression>",
				),
			},
		},
		{
			name:    "toplevel_extraneous_before_declaration",
			code:    "else param p = 1;",
			dmlcTip: "error ESYNTAX: syntax error at 'else'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					1,
					"else",
					"extraneous input 'else' expecting <declaration>",
				),
			},
		},
		{
			name: "object_extraneous_before_declaration",
			code: "bank b {\n" +
				"    else param p = 1;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'else'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					5,
					"else",
					"extraneous input 'else' expecting {<declaration>, '}'}",
				),
			},
		},
		{
			name: "sequence_extraneous_before_typeident",
			code: "dml 1.4;\n" +
				"provisional explicit_param_decls;\n" +
				"device test;\n" +
				"param p: sequence(const int);",
			dmlcTip: "error ESYNTAX: syntax error at 'const'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					19,
					"const",
					"extraneous input 'const' expecting <type>",
				),
			},
		},
		{
			name: "method_extraneous_before_statement",
			code: "method m() {\n" +
				"    else return;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'else'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					5,
					"else",
					"extraneous input 'else' expecting {<statement>, '}'}",
				),
			},
		},
		{
			name: "method_hash_if_condition_assign",
			code: "method init() {\n" +
				"    #if (a = b) ;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '='",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					12,
					"=",
					"syntax error at '=' assign is not allowed "+
						"inside condition",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '=' expecting ')'",
			),
		},
		{
			name: "toplevel_hash_if_condition_assign",
			code: "#if (a = b) {\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '='",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					3,
					8,
					"=",
					"syntax error at '=' assign is not allowed "+
						"inside condition",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '=' expecting ')'",
			),
		},
		{
			name: "object_hash_if_condition_assignop",
			code: "bank b {\n" +
				"    #if (a += b) {\n" +
				"        param p = 1;\n" +
				"    }\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '+='",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					12,
					"+=",
					"syntax error at '+=' assign is not allowed "+
						"inside condition",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '+=' expecting ')'",
			),
		},
		{
			name: "while_condition_assign",
			code: "method init() {\n" +
				"    while (a = b) ;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '='",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					14,
					"=",
					"syntax error at '=' assign is not allowed "+
						"inside condition",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '=' expecting ')'",
			),
		},
		{
			name: "do_while_condition_assignop",
			code: "method init() {\n" +
				"    do ; while (a -= b);\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '-='",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					19,
					"-=",
					"syntax error at '-=' assign is not allowed "+
						"inside condition",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '-=' expecting ')'",
			),
		},
		{
			name: "for_condition_assign",
			code: "method init() {\n" +
				"    for (; a = b; ) ;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '='",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					14,
					"=",
					"syntax error at '=' assign is not allowed "+
						"inside condition",
				),
				syntaxErr(
					4,
					19,
					")",
					"extraneous input ')' expecting "+
						"{<statement>, '}'}",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '=' expecting ';'",
			),
		},
		{
			name: "assert_condition_assign",
			code: "method init() {\n" +
				"    assert a = b;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '='",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					14,
					"=",
					"syntax error at '=' assign is not allowed "+
						"inside condition",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '=' expecting ';'",
			),
		},
		{
			name: "select_where_condition_assign",
			code: "method init() {\n" +
				"    select x in (list) where (a = b) ;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'select': reserved word",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					33,
					"=",
					"syntax error at '=' assign is not allowed "+
						"inside condition",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '=' expecting ')'",
			),
		},
		{
			name: "hash_select_where_condition_assignop",
			code: "method init() {\n" +
				"    #select x in (list) where (a += b) ;\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at '+='",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					4,
					34,
					"+=",
					"syntax error at '+=' assign is not allowed "+
						"inside condition",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"mismatched input '+=' expecting ')'",
			),
		},
		{
			name: "object_context_hash_else_without_hash",
			code: "bank b {\n" +
				"    #if (false) {\n" +
				"        param p = 1;\n" +
				"    } else {\n" +
				"        param p = 2;\n" +
				"    }\n" +
				"}",
			dmlcTip: "error ESYNTAX: syntax error at 'else': " +
				"invalid 'else', use '#else'",
			expected: []dmlex.SyntaxErrorInfo{
				syntaxErr(
					6,
					7,
					"else",
					"syntax error at 'else' invalid 'else', use '#else'",
				),
			},
			masked: MaskUnformattedSyntaxError(
				"extraneous input 'else' expecting object declarations",
			),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runSyntaxErrorTestCase(t, &tc)
		})
	}
}
