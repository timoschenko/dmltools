// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

type TypeofPostfixExprContext struct {
	TypeofExprContext
}

func (s *TypeofPostfixExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TypeofPostfixExprContext) PrimaryExpr() IPrimaryExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IPrimaryExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IPrimaryExprContext)
}

func (s *TypeofPostfixExprContext) AllExpressionAccessIdent() []IExpressionAccessIdentContext {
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

func (s *TypeofPostfixExprContext) ExpressionAccessIdent(i int) IExpressionAccessIdentContext {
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

func (s *TypeofPostfixExprContext) AllLBRACK() []antlr.TerminalNode {
	return s.GetTokens(dmlParserLBRACK)
}

func (s *TypeofPostfixExprContext) LBRACK(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserLBRACK, i)
}

func (s *TypeofPostfixExprContext) AllExpression() []IExpressionContext {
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

func (s *TypeofPostfixExprContext) Expression(i int) IExpressionContext {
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

func (s *TypeofPostfixExprContext) AllRBRACK() []antlr.TerminalNode {
	return s.GetTokens(dmlParserRBRACK)
}

func (s *TypeofPostfixExprContext) RBRACK(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserRBRACK, i)
}

func (s *TypeofPostfixExprContext) AllLPAREN() []antlr.TerminalNode {
	return s.GetTokens(dmlParserLPAREN)
}

func (s *TypeofPostfixExprContext) LPAREN(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserLPAREN, i)
}

func (s *TypeofPostfixExprContext) AllRPAREN() []antlr.TerminalNode {
	return s.GetTokens(dmlParserRPAREN)
}

func (s *TypeofPostfixExprContext) RPAREN(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserRPAREN, i)
}

func (s *TypeofPostfixExprContext) AllINC() []antlr.TerminalNode {
	return s.GetTokens(dmlParserINC)
}

func (s *TypeofPostfixExprContext) INC(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserINC, i)
}

func (s *TypeofPostfixExprContext) AllDEC() []antlr.TerminalNode {
	return s.GetTokens(dmlParserDEC)
}

func (s *TypeofPostfixExprContext) DEC(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserDEC, i)
}

func (s *TypeofPostfixExprContext) AllDOT() []antlr.TerminalNode {
	return s.GetTokens(dmlParserDOT)
}

func (s *TypeofPostfixExprContext) DOT(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserDOT, i)
}

func (s *TypeofPostfixExprContext) AllARROW() []antlr.TerminalNode {
	return s.GetTokens(dmlParserARROW)
}

func (s *TypeofPostfixExprContext) ARROW(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserARROW, i)
}

func (s *TypeofPostfixExprContext) AllBitSlice() []IBitSliceContext {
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

func (s *TypeofPostfixExprContext) BitSlice(i int) IBitSliceContext {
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

func (s *TypeofPostfixExprContext) AllSingleInitializerArray() []ISingleInitializerArrayContext {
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

func (s *TypeofPostfixExprContext) SingleInitializerArray(i int) ISingleInitializerArrayContext {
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

func (s *TypeofPostfixExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterTypeofPostfixExpr(s)
	}
}

func (s *TypeofPostfixExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitTypeofPostfixExpr(s)
	}
}

func NewTypeofPostfixExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *TypeofPostfixExprContext {
	var p = new(TypeofPostfixExprContext)

	InitEmptyTypeofExprContext(&p.TypeofExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*TypeofExprContext))

	return p
}
