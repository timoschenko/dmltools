// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

type NewExprContext struct {
	UnaryExprContext
}

func (s *NewExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *NewExprContext) NEW() antlr.TerminalNode {
	return s.GetToken(dmlParserNEW, 0)
}

func (s *NewExprContext) Ctypedecl() ICtypedeclContext {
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

func (s *NewExprContext) AllLBRACK() []antlr.TerminalNode {
	return s.GetTokens(dmlParserLBRACK)
}

func (s *NewExprContext) LBRACK(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserLBRACK, i)
}

func (s *NewExprContext) AllExpression() []IExpressionContext {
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

func (s *NewExprContext) Expression(i int) IExpressionContext {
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

func (s *NewExprContext) AllRBRACK() []antlr.TerminalNode {
	return s.GetTokens(dmlParserRBRACK)
}

func (s *NewExprContext) RBRACK(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserRBRACK, i)
}

func (s *NewExprContext) AllExpressionAccessIdent() []IExpressionAccessIdentContext {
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

func (s *NewExprContext) ExpressionAccessIdent(i int) IExpressionAccessIdentContext {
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

func (s *NewExprContext) AllLPAREN() []antlr.TerminalNode {
	return s.GetTokens(dmlParserLPAREN)
}

func (s *NewExprContext) LPAREN(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserLPAREN, i)
}

func (s *NewExprContext) AllRPAREN() []antlr.TerminalNode {
	return s.GetTokens(dmlParserRPAREN)
}

func (s *NewExprContext) RPAREN(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserRPAREN, i)
}

func (s *NewExprContext) AllINC() []antlr.TerminalNode {
	return s.GetTokens(dmlParserINC)
}

func (s *NewExprContext) INC(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserINC, i)
}

func (s *NewExprContext) AllDEC() []antlr.TerminalNode {
	return s.GetTokens(dmlParserDEC)
}

func (s *NewExprContext) DEC(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserDEC, i)
}

func (s *NewExprContext) AllDOT() []antlr.TerminalNode {
	return s.GetTokens(dmlParserDOT)
}

func (s *NewExprContext) DOT(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserDOT, i)
}

func (s *NewExprContext) AllARROW() []antlr.TerminalNode {
	return s.GetTokens(dmlParserARROW)
}

func (s *NewExprContext) ARROW(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserARROW, i)
}

func (s *NewExprContext) AllSingleInitializerArray() []ISingleInitializerArrayContext {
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

func (s *NewExprContext) SingleInitializerArray(i int) ISingleInitializerArrayContext {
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

func (s *NewExprContext) AllBitSlice() []IBitSliceContext {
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

func (s *NewExprContext) BitSlice(i int) IBitSliceContext {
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

func (s *NewExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterNewExpr(s)
	}
}

func (s *NewExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitNewExpr(s)
	}
}

func NewNewExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *NewExprContext {
	var p = new(NewExprContext)

	InitEmptyUnaryExprContext(&p.UnaryExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*UnaryExprContext))

	return p
}
