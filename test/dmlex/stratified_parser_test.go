// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package test_dmlex

import (
	"fmt"
	"testing"

	"github.com/antlr4-go/antlr/v4"
	"github.com/timoschenko/dmltools/pkg/dmlex"
)

func parseExprContext(
	t *testing.T,
	exprStr string,
) dmlex.IExpressionContext {
	t.Helper()

	code := fmt.Sprintf("dml 1.4;\nconstant TESTCASE = %s;\n", exprStr)
	el := dmlex.NewErrorListener("test.dml", 0)
	file := dmlex.ParseStream(antlr.NewInputStream(code), el)
	tree := file.Parser.Dml()
	if len(el.Errors) > 0 {
		t.Fatalf(
			"unexpected syntax errors for %q: %v",
			exprStr,
			el.Errors,
		)
	}

	stmts := tree.DeviceStatements().AllDeviceStatement()
	if len(stmts) != 1 || stmts[0].ConstantStatement() == nil {
		t.Fatalf("expected 1 constantStatement for %q", exprStr)
	}
	return stmts[0].ConstantStatement().Expression()
}

func parseSingleMethodStmt(
	t *testing.T,
	stmtStr string,
) dmlex.IStatementContext {
	t.Helper()

	code := fmt.Sprintf("dml 1.4;\nmethod m() {\n    %s\n}\n", stmtStr)
	el := dmlex.NewErrorListener("test.dml", 0)
	file := dmlex.ParseStream(antlr.NewInputStream(code), el)
	tree := file.Parser.Dml()
	if len(el.Errors) > 0 {
		t.Fatalf(
			"unexpected syntax errors for %q: %v",
			stmtStr,
			el.Errors,
		)
	}

	stmts := tree.DeviceStatements().AllDeviceStatement()
	if len(stmts) != 1 || stmts[0].MethodUnified() == nil {
		t.Fatalf("expected 1 methodUnified for %q", stmtStr)
	}
	def, ok := stmts[0].MethodUnified().(*dmlex.MethodUnifiedDefinitionContext)
	if !ok {
		t.Fatalf("expected methodUnified definition for %q", stmtStr)
	}
	body := def.AllStatement()
	if len(body) != 1 {
		t.Fatalf("expected 1 method body statement, got %d", len(body))
	}
	return body[0]
}

func unwrapAdditive(
	t *testing.T,
	expr dmlex.IExpressionContext,
) dmlex.IAdditiveExprContext {
	t.Helper()

	lor := expr.LogicalOrExpr()
	land := lor.LogicalAndExpr(0)
	bor := land.BitwiseOrExpr(0)
	bxor := bor.BitwiseXorExpr(0)
	band := bxor.BitwiseAndExpr(0)
	eq := band.EqualityExpr(0)
	rel := eq.RelationalExpr(0)
	shift := rel.ShiftExpr(0)
	return shift.AdditiveExpr(0)
}

func unwrapUnary(
	t *testing.T,
	expr dmlex.IExpressionContext,
) dmlex.IUnaryExprContext {
	t.Helper()

	add := unwrapAdditive(t, expr)
	mul := add.MultiplicativeExpr(0)
	return mul.UnaryExpr(0)
}

func unwrapPostfix(
	t *testing.T,
	expr dmlex.IExpressionContext,
) dmlex.IPostfixExprContext {
	t.Helper()

	unary := unwrapUnary(t, expr)
	postUnary, ok := unary.(*dmlex.PostfixUnaryExprContext)
	if !ok {
		t.Fatalf("expected *PostfixUnaryExprContext, got %T", unary)
	}
	return postUnary.PostfixExpr()
}

func TestStratifiedExpression_PrecedenceAndChaining(t *testing.T) {
	t.Parallel()

	t.Run("mul_binds_tighter_than_add", func(t *testing.T) {
		t.Parallel()

		expr := parseExprContext(t, "a + b * c")
		add := unwrapAdditive(t, expr)
		if len(add.AllMultiplicativeExpr()) != 2 || len(add.AllADD()) != 1 {
			t.Fatalf(
				"expected 2 multiplicative operands and 1 '+', got %d / %d",
				len(add.AllMultiplicativeExpr()),
				len(add.AllADD()),
			)
		}
		left := add.MultiplicativeExpr(0)
		if len(left.AllUnaryExpr()) != 1 {
			t.Fatalf(
				"expected single LHS unary, got %d",
				len(left.AllUnaryExpr()),
			)
		}
		right := add.MultiplicativeExpr(1)
		if len(right.AllUnaryExpr()) != 2 || len(right.AllMUL()) != 1 {
			t.Fatalf(
				"expected 2 unary operands and 1 '*' on RHS, got %d / %d",
				len(right.AllUnaryExpr()),
				len(right.AllMUL()),
			)
		}
	})

	t.Run("parens_override_precedence", func(t *testing.T) {
		t.Parallel()

		expr := parseExprContext(t, "(a + b) * c")
		add := unwrapAdditive(t, expr)
		if len(add.AllMultiplicativeExpr()) != 1 {
			t.Fatalf("expected 1 multiplicative term, got %d",
				len(add.AllMultiplicativeExpr()))
		}
		mul := add.MultiplicativeExpr(0)
		if len(mul.AllUnaryExpr()) != 2 || len(mul.AllMUL()) != 1 {
			t.Fatalf("expected 2 unary terms in '*', got %d",
				len(mul.AllUnaryExpr()))
		}
		lhsPost, ok := mul.UnaryExpr(0).(*dmlex.PostfixUnaryExprContext)
		if !ok {
			t.Fatalf(
				"expected PostfixUnaryExprContext, got %T",
				mul.UnaryExpr(0),
			)
		}
		paren, ok := lhsPost.PostfixExpr().PrimaryExpr().(*dmlex.ParenExprContext)
		if !ok {
			t.Fatalf("expected ParenExprContext, got %T",
				lhsPost.PostfixExpr().PrimaryExpr())
		}
		innerAdd := unwrapAdditive(t, paren.Expression())
		if len(innerAdd.AllMultiplicativeExpr()) != 2 ||
			len(innerAdd.AllADD()) != 1 {
			t.Fatalf("expected inner 'a + b' additive expr")
		}
	})

	t.Run("flat_additive_and_equality_chaining", func(t *testing.T) {
		t.Parallel()

		addExpr := parseExprContext(t, "a - b + c")
		add := unwrapAdditive(t, addExpr)
		if len(add.AllMultiplicativeExpr()) != 3 ||
			len(add.AllSUB()) != 1 || len(add.AllADD()) != 1 {
			t.Fatalf(
				"expected 3 operands, 1 '-', 1 '+' in flat additiveExpr, got %d / %d / %d",
				len(add.AllMultiplicativeExpr()),
				len(add.AllSUB()),
				len(add.AllADD()),
			)
		}
		if add.GetOp() == nil || add.GetOp().GetText() != "+" {
			t.Fatalf("expected last op '+', got %v", add.GetOp())
		}

		eqExpr := parseExprContext(t, "a == b != c")
		eq := eqExpr.LogicalOrExpr().
			LogicalAndExpr(0).
			BitwiseOrExpr(0).
			BitwiseXorExpr(0).
			BitwiseAndExpr(0).
			EqualityExpr(0)
		if len(eq.AllRelationalExpr()) != 3 ||
			len(eq.AllEQUAL()) != 1 || len(eq.AllNOTEQUAL()) != 1 {
			t.Fatalf(
				"expected 3 operands, 1 '==', 1 '!=' in equalityExpr, got %d / %d / %d",
				len(eq.AllRelationalExpr()),
				len(eq.AllEQUAL()),
				len(eq.AllNOTEQUAL()),
			)
		}
		if eq.GetOp() == nil || eq.GetOp().GetText() != "!=" {
			t.Fatalf("expected last op '!=', got %v", eq.GetOp())
		}
	})

	t.Run("logical_and_binds_tighter_than_or", func(t *testing.T) {
		t.Parallel()

		expr := parseExprContext(t, "a && b || c")
		lor := expr.LogicalOrExpr()
		if len(lor.AllLogicalAndExpr()) != 2 || len(lor.AllOR()) != 1 {
			t.Fatalf("expected 2 logicalAnd operands under '||'")
		}
		land := lor.LogicalAndExpr(0)
		if len(land.AllBitwiseOrExpr()) != 2 || len(land.AllAND()) != 1 {
			t.Fatalf("expected 2 operands under LHS '&&'")
		}
	})

	t.Run("ternary_right_associative", func(t *testing.T) {
		t.Parallel()

		for _, tc := range []struct {
			name    string
			code    string
			isConst bool
		}{
			{"runtime", "a ? b : c ? d : e", false},
			{"const", "a #? b #: c #? d #: e", true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				root := parseExprContext(t, tc.code)
				if tc.isConst && root.ALT_QUESTION() == nil {
					t.Fatalf("expected ALT_QUESTION on root ternary")
				}
				if !tc.isConst && root.QUESTION() == nil {
					t.Fatalf("expected QUESTION on root ternary")
				}
				if len(root.AllExpression()) != 2 {
					t.Fatalf("expected 2 branch expressions, got %d",
						len(root.AllExpression()))
				}
				rhs := root.Expression(1)
				if len(rhs.AllExpression()) != 2 {
					t.Fatalf("expected nested ternary in false branch, got %d",
						len(rhs.AllExpression()))
				}
			})
		}
	})
}

func TestStratifiedExpression_UnaryAndPrimaryForms(t *testing.T) {
	t.Parallel()

	t.Run("prefix_unary_stack", func(t *testing.T) {
		t.Parallel()

		expr := parseExprContext(t, "~*p")
		outer, ok := unwrapUnary(t, expr).(*dmlex.PrefixUnaryExprContext)
		if !ok || outer.TILDE() == nil {
			t.Fatalf("expected outer '~' PrefixUnaryExprContext")
		}
		inner, ok := outer.UnaryExpr().(*dmlex.PrefixUnaryExprContext)
		if !ok || inner.MUL() == nil {
			t.Fatalf("expected inner '*' PrefixUnaryExprContext")
		}
	})

	t.Run("unary_binds_tighter_than_binary", func(t *testing.T) {
		t.Parallel()

		expr := parseExprContext(t, "!a + b")
		add := unwrapAdditive(t, expr)
		if len(add.AllMultiplicativeExpr()) != 2 {
			t.Fatalf("expected 2 additive operands")
		}
		lhs, ok := add.MultiplicativeExpr(0).
			UnaryExpr(0).(*dmlex.PrefixUnaryExprContext)
		if !ok || lhs.BANG() == nil {
			t.Fatalf("expected '!' prefix unary on LHS")
		}
	})

	t.Run("sizeoftype_unparen_vs_paren", func(t *testing.T) {
		t.Parallel()

		unparen := unwrapUnary(t, parseExprContext(t, "sizeoftype uint32"))
		uCtx, ok := unparen.(*dmlex.SizeoftypeUnparenExprContext)
		if !ok {
			t.Fatalf("expected *SizeoftypeUnparenExprContext, got %T", unparen)
		}
		if uCtx.Ctypedecl().GetText() != "uint32" {
			t.Fatalf(
				"got type %q, want %q",
				uCtx.Ctypedecl().GetText(),
				"uint32",
			)
		}

		paren := unwrapPostfix(t, parseExprContext(t, "sizeoftype(uint32)"))
		pCtx, ok := paren.PrimaryExpr().(*dmlex.SizeoftypeParenExprContext)
		if !ok {
			t.Fatalf("expected *SizeoftypeParenExprContext, got %T",
				paren.PrimaryExpr())
		}
		if pCtx.LPAREN() == nil || pCtx.RPAREN() == nil ||
			pCtx.Ctypedecl().GetText() != "uint32" {
			t.Fatalf(
				"unexpected SizeoftypeParenExprContext: %s",
				pCtx.GetText(),
			)
		}
	})

	t.Run("special_primary_and_new", func(t *testing.T) {
		t.Parallel()

		newExpr := unwrapUnary(t, parseExprContext(t, "new int[10]"))
		nCtx, ok := newExpr.(*dmlex.NewExprContext)
		if !ok || nCtx.Ctypedecl().GetText() != "int" ||
			len(nCtx.AllExpression()) != 1 {
			t.Fatalf("unexpected NewExprContext: %T", newExpr)
		}

		for _, code := range []string{
			"new int[10][0]",
			"new s_t.f",
			"new s_t->f",
			"new s_t[2][0].f",
			"new int()",
			"new int++",
		} {
			parsed := unwrapUnary(t, parseExprContext(t, code))
			if _, isNew := parsed.(*dmlex.NewExprContext); !isNew {
				t.Fatalf(
					"expected *NewExprContext for %q, got %T",
					code,
					parsed,
				)
			}
		}

		el := dmlex.NewErrorListener("test.dml", 0)
		file := dmlex.ParseStream(
			antlr.NewInputStream("dml 1.4;\nconstant C = new int[10:0];\n"),
			el,
		)
		_ = file.Parser.Dml()
		if len(el.Errors) == 0 {
			t.Fatalf("expected syntax error for new int[10:0]")
		}

		strExpr := unwrapPostfix(t, parseExprContext(t, "stringify(a + b)"))
		if _, ok := strExpr.PrimaryExpr().(*dmlex.StringifyExprContext); !ok {
			t.Fatalf("expected *StringifyExprContext, got %T",
				strExpr.PrimaryExpr())
		}

		castExpr := unwrapPostfix(t, parseExprContext(t, "cast(x, const int*)"))
		if _, ok := castExpr.PrimaryExpr().(*dmlex.CastExprContext); !ok {
			t.Fatalf(
				"expected *CastExprContext, got %T",
				castExpr.PrimaryExpr(),
			)
		}

		eachExpr := unwrapPostfix(
			t,
			parseExprContext(t, "each item in (items)"),
		)
		if _, ok := eachExpr.PrimaryExpr().(*dmlex.EachExprContext); !ok {
			t.Fatalf(
				"expected *EachExprContext, got %T",
				eachExpr.PrimaryExpr(),
			)
		}

		arrExpr := unwrapPostfix(t, parseExprContext(t, "[1, 2, 3]"))
		if _, ok := arrExpr.PrimaryExpr().(*dmlex.ArrayLiteralExprContext); !ok {
			t.Fatalf("expected *ArrayLiteralExprContext, got %T",
				arrExpr.PrimaryExpr())
		}
	})
}

func TestStratifiedExpression_PostfixChaining(t *testing.T) {
	t.Parallel()

	t.Run("empty_and_nonempty_calls", func(t *testing.T) {
		t.Parallel()

		empty := unwrapPostfix(t, parseExprContext(t, "func()"))
		if len(empty.AllLPAREN()) != 1 || len(empty.AllRPAREN()) != 1 ||
			len(empty.AllSingleInitializerArray()) != 0 {
			t.Fatalf("unexpected empty call shape in PostfixExprContext")
		}

		withArgs := unwrapPostfix(t, parseExprContext(t, "func(a, b)"))
		if len(withArgs.AllSingleInitializerArray()) != 1 ||
			len(
				withArgs.SingleInitializerArray(0).AllSingleInitializer(),
			) != 2 {
			t.Fatalf("unexpected 2-arg call shape in PostfixExprContext")
		}
	})

	t.Run("mixed_postfix_chain", func(t *testing.T) {
		t.Parallel()

		post := unwrapPostfix(
			t,
			parseExprContext(t, "obj->arr[i](1, 2)[7:0, be]++"),
		)
		if _, ok := post.PrimaryExpr().(*dmlex.LiteralAtomContext); !ok {
			t.Fatalf("expected LiteralAtomContext base, got %T",
				post.PrimaryExpr())
		}
		if len(post.AllARROW()) != 1 ||
			len(post.AllExpressionAccessIdent()) != 1 ||
			len(post.AllLBRACK()) != 2 ||
			len(post.AllExpression()) != 2 ||
			len(post.AllBitSlice()) != 1 ||
			len(post.AllLPAREN()) != 1 ||
			len(post.AllSingleInitializerArray()) != 1 ||
			len(post.AllINC()) != 1 {
			t.Fatalf(
				"unexpected mixed postfix counts: arrow=%d bracks=%d slice=%d calls=%d inc=%d",
				len(post.AllARROW()),
				len(post.AllLBRACK()),
				len(post.AllBitSlice()),
				len(post.AllLPAREN()),
				len(post.AllINC()),
			)
		}
		bs := post.BitSlice(0)
		if bs.Expression() == nil || bs.Endianflag() == nil ||
			bs.Endianflag().Ident().GetText() != "be" {
			t.Fatalf("unexpected bitSlice: %s", bs.GetText())
		}
	})
}

func TestStratifiedGrammar_TypeofForms(t *testing.T) {
	t.Parallel()

	validCases := []struct {
		name      string
		decl      string
		checkNode func(t *testing.T, expr dmlex.ITypeofExprContext)
	}{
		{
			name: "paren_expr",
			decl: "session typeof(1 + 2) v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				pf, ok := expr.(*dmlex.TypeofPostfixExprContext)
				if !ok {
					t.Fatalf(
						"expected *TypeofPostfixExprContext, got %T",
						expr,
					)
				}
				if _, isParen := pf.PrimaryExpr().(*dmlex.ParenExprContext); !isParen {
					t.Fatalf(
						"expected *ParenExprContext, got %T",
						pf.PrimaryExpr(),
					)
				}
			},
		},
		{
			name: "paren_subscript",
			decl: "session typeof(a[0]) v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				if _, ok := expr.(*dmlex.TypeofPostfixExprContext); !ok {
					t.Fatalf(
						"expected *TypeofPostfixExprContext, got %T",
						expr,
					)
				}
			},
		},
		{
			name: "unparen_ident",
			decl: "session typeof ident v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				pf, ok := expr.(*dmlex.TypeofPostfixExprContext)
				if !ok || pf.GetText() != "ident" {
					t.Fatalf(
						"unexpected typeofExpr: %T %q",
						expr,
						expr.GetText(),
					)
				}
			},
		},
		{
			name: "unparen_deref_and_member_chain",
			decl: "session typeof *a.b->c v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				pre, ok := expr.(*dmlex.TypeofPrefixExprContext)
				if !ok {
					t.Fatalf(
						"expected *TypeofPrefixExprContext, got %T",
						expr,
					)
				}
				pf, ok := pre.TypeofExpr().(*dmlex.TypeofPostfixExprContext)
				if !ok || len(pf.AllExpressionAccessIdent()) != 2 {
					t.Fatalf(
						"expected deref member chain, got %T",
						pre.TypeofExpr(),
					)
				}
			},
		},
		{
			name: "unparen_addressof_this",
			decl: "session typeof &this.reg v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				if _, ok := expr.(*dmlex.TypeofPrefixExprContext); !ok {
					t.Fatalf(
						"expected *TypeofPrefixExprContext, got %T",
						expr,
					)
				}
			},
		},
		{
			name: "unparen_subscript_and_member",
			decl: "session typeof a[0].b v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				pf, ok := expr.(*dmlex.TypeofPostfixExprContext)
				if !ok || len(pf.AllLBRACK()) != 1 {
					t.Fatalf("expected subscripted typeof, got %T", expr)
				}
			},
		},
		{
			name: "unparen_call",
			decl: "session typeof f() v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				if _, ok := expr.(*dmlex.TypeofPostfixExprContext); !ok {
					t.Fatalf(
						"expected *TypeofPostfixExprContext, got %T",
						expr,
					)
				}
			},
		},
		{
			name: "unparen_sizeof",
			decl: "session typeof sizeof a v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				if _, ok := expr.(*dmlex.TypeofPrefixExprContext); !ok {
					t.Fatalf(
						"expected *TypeofPrefixExprContext, got %T",
						expr,
					)
				}
			},
		},
		{
			name: "unparen_sizeoftype",
			decl: "session typeof sizeoftype int v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				if _, ok := expr.(*dmlex.TypeofSizeoftypeExprContext); !ok {
					t.Fatalf(
						"expected *TypeofSizeoftypeExprContext, got %T",
						expr,
					)
				}
			},
		},
		{
			name: "unparen_cast",
			decl: "session typeof cast(0, int) v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				pf, ok := expr.(*dmlex.TypeofPostfixExprContext)
				if !ok {
					t.Fatalf(
						"expected *TypeofPostfixExprContext, got %T",
						expr,
					)
				}
				if _, isCast := pf.PrimaryExpr().(*dmlex.CastExprContext); !isCast {
					t.Fatalf(
						"expected *CastExprContext, got %T",
						pf.PrimaryExpr(),
					)
				}
			},
		},
		{
			name: "paren_member",
			decl: "session typeof (s).f v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				pf, ok := expr.(*dmlex.TypeofPostfixExprContext)
				if !ok || len(pf.AllExpressionAccessIdent()) != 1 {
					t.Fatalf("expected (s).f typeof, got %T", expr)
				}
			},
		},
		{
			name: "unparen_pointer_decl",
			decl: "session typeof s.f *p;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				if _, ok := expr.(*dmlex.TypeofPostfixExprContext); !ok {
					t.Fatalf(
						"expected *TypeofPostfixExprContext, got %T",
						expr,
					)
				}
			},
		},
		{
			name: "unparen_new_postfix",
			decl: "session typeof new int[10][0] v;",
			checkNode: func(t *testing.T, expr dmlex.ITypeofExprContext) {
				t.Helper()
				if _, ok := expr.(*dmlex.TypeofNewExprContext); !ok {
					t.Fatalf(
						"expected *TypeofNewExprContext, got %T",
						expr,
					)
				}
			},
		},
	}

	for _, tc := range validCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			code := "dml 1.4;\n" + tc.decl + "\n"
			el := dmlex.NewErrorListener("test.dml", 0)
			file := dmlex.ParseStream(antlr.NewInputStream(code), el)
			tree := file.Parser.Dml()
			if len(el.Errors) > 0 {
				t.Fatalf("unexpected errors for %q: %v", tc.decl, el.Errors)
			}
			stmt := tree.DeviceStatements().DeviceStatement(0)
			sess := stmt.Object().SessionOrSavedStatement().SessionOrSavedDecl()
			typeofCtx := sess.CvarDecl().Cdecl().Basetype().Typeof()
			if typeofCtx == nil || typeofCtx.TypeofExpr() == nil {
				t.Fatalf("expected TypeofContext for %q", tc.decl)
			}
			tc.checkNode(t, typeofCtx.TypeofExpr())
		})
	}

	t.Run("rejects_unparenthesized_binary_op", func(t *testing.T) {
		t.Parallel()

		code := "dml 1.4;\nsession typeof a + b v;\n"
		el := dmlex.NewErrorListener("test.dml", 0)
		file := dmlex.ParseStream(antlr.NewInputStream(code), el)
		_ = file.Parser.Dml()
		if len(el.Errors) == 0 {
			t.Fatalf("expected syntax error for unparenthesized typeof a + b")
		}
	})
}

func TestStratifiedGrammar_Assignop(t *testing.T) {
	t.Parallel()

	ops := []string{
		"+=", "-=", "*=", "/=", "%=", "|=", "&=", "^=", "<<=", ">>=",
	}
	for _, op := range ops {
		t.Run(op, func(t *testing.T) {
			t.Parallel()

			stmt := parseSingleMethodStmt(t, fmt.Sprintf("x %s y + 1;", op))
			aop := stmt.Assignop()
			if aop == nil {
				t.Fatalf("expected AssignopContext for op %q", op)
			}
			if aop.GetOp() == nil || aop.GetOp().GetText() != op {
				t.Fatalf("got op %v, want %q", aop.GetOp(), op)
			}
			if len(aop.AllExpression()) != 2 {
				t.Fatalf(
					"expected 2 expressions, got %d",
					len(aop.AllExpression()),
				)
			}
		})
	}
}
