// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

type TypeofNewExprContext struct {
	TypeofExprContext
}

func (s *TypeofNewExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TypeofNewExprContext) NEW() antlr.TerminalNode {
	return s.GetToken(dmlParserNEW, 0)
}

func (s *TypeofNewExprContext) Ctypedecl() ICtypedeclContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ICtypedeclContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ICtypedeclContext)
}

func (s *TypeofNewExprContext) AllLBRACK() []antlr.TerminalNode {
	return s.GetTokens(dmlParserLBRACK)
}

func (s *TypeofNewExprContext) LBRACK(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserLBRACK, i)
}

func (s *TypeofNewExprContext) AllExpression() []IExpressionContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionContext); ok {
			len++
		}
	}

	tst := make([]IExpressionContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionContext); ok {
			tst[i] = t.(IExpressionContext)
			i++
		}
	}

	return tst
}

func (s *TypeofNewExprContext) Expression(i int) IExpressionContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionContext)
}

func (s *TypeofNewExprContext) AllRBRACK() []antlr.TerminalNode {
	return s.GetTokens(dmlParserRBRACK)
}

func (s *TypeofNewExprContext) RBRACK(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserRBRACK, i)
}

func (s *TypeofNewExprContext) AllExpressionAccessIdent() []IExpressionAccessIdentContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IExpressionAccessIdentContext); ok {
			len++
		}
	}

	tst := make([]IExpressionAccessIdentContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IExpressionAccessIdentContext); ok {
			tst[i] = t.(IExpressionAccessIdentContext)
			i++
		}
	}

	return tst
}

func (s *TypeofNewExprContext) ExpressionAccessIdent(i int) IExpressionAccessIdentContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IExpressionAccessIdentContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IExpressionAccessIdentContext)
}

func (s *TypeofNewExprContext) AllLPAREN() []antlr.TerminalNode {
	return s.GetTokens(dmlParserLPAREN)
}

func (s *TypeofNewExprContext) LPAREN(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserLPAREN, i)
}

func (s *TypeofNewExprContext) AllRPAREN() []antlr.TerminalNode {
	return s.GetTokens(dmlParserRPAREN)
}

func (s *TypeofNewExprContext) RPAREN(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserRPAREN, i)
}

func (s *TypeofNewExprContext) AllINC() []antlr.TerminalNode {
	return s.GetTokens(dmlParserINC)
}

func (s *TypeofNewExprContext) INC(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserINC, i)
}

func (s *TypeofNewExprContext) AllDEC() []antlr.TerminalNode {
	return s.GetTokens(dmlParserDEC)
}

func (s *TypeofNewExprContext) DEC(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserDEC, i)
}

func (s *TypeofNewExprContext) AllDOT() []antlr.TerminalNode {
	return s.GetTokens(dmlParserDOT)
}

func (s *TypeofNewExprContext) DOT(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserDOT, i)
}

func (s *TypeofNewExprContext) AllARROW() []antlr.TerminalNode {
	return s.GetTokens(dmlParserARROW)
}

func (s *TypeofNewExprContext) ARROW(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserARROW, i)
}

func (s *TypeofNewExprContext) AllSingleInitializerArray() []ISingleInitializerArrayContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(ISingleInitializerArrayContext); ok {
			len++
		}
	}

	tst := make([]ISingleInitializerArrayContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(ISingleInitializerArrayContext); ok {
			tst[i] = t.(ISingleInitializerArrayContext)
			i++
		}
	}

	return tst
}

func (s *TypeofNewExprContext) SingleInitializerArray(i int) ISingleInitializerArrayContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ISingleInitializerArrayContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(ISingleInitializerArrayContext)
}

func (s *TypeofNewExprContext) AllBitSlice() []IBitSliceContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IBitSliceContext); ok {
			len++
		}
	}

	tst := make([]IBitSliceContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IBitSliceContext); ok {
			tst[i] = t.(IBitSliceContext)
			i++
		}
	}

	return tst
}

func (s *TypeofNewExprContext) BitSlice(i int) IBitSliceContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IBitSliceContext); ok {
			if j == i {
				t = ctx.(antlr.RuleContext)
				break
			}
			j++
		}
	}

	if t == nil {
		return nil
	}

	return t.(IBitSliceContext)
}

func (s *TypeofNewExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterTypeofNewExpr(s)
	}
}

func (s *TypeofNewExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitTypeofNewExpr(s)
	}
}

func NewTypeofNewExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *TypeofNewExprContext {
	var p = new(TypeofNewExprContext)

	InitEmptyTypeofExprContext(&p.TypeofExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*TypeofExprContext))

	return p
}
