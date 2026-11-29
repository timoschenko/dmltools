// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

// IPostfixExprContext is an interface to support dynamic dispatch.
type IPostfixExprContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// Getter signatures
	PrimaryExpr() IPrimaryExprContext
	AllExpressionAccessIdent() []IExpressionAccessIdentContext
	ExpressionAccessIdent(i int) IExpressionAccessIdentContext
	AllLBRACK() []antlr.TerminalNode
	LBRACK(i int) antlr.TerminalNode
	AllExpression() []IExpressionContext
	Expression(i int) IExpressionContext
	AllRBRACK() []antlr.TerminalNode
	RBRACK(i int) antlr.TerminalNode
	AllLPAREN() []antlr.TerminalNode
	LPAREN(i int) antlr.TerminalNode
	AllRPAREN() []antlr.TerminalNode
	RPAREN(i int) antlr.TerminalNode
	AllINC() []antlr.TerminalNode
	INC(i int) antlr.TerminalNode
	AllDEC() []antlr.TerminalNode
	DEC(i int) antlr.TerminalNode
	AllDOT() []antlr.TerminalNode
	DOT(i int) antlr.TerminalNode
	AllARROW() []antlr.TerminalNode
	ARROW(i int) antlr.TerminalNode
	AllBitSlice() []IBitSliceContext
	BitSlice(i int) IBitSliceContext
	AllSingleInitializerArray() []ISingleInitializerArrayContext
	SingleInitializerArray(i int) ISingleInitializerArrayContext

	// IsPostfixExprContext differentiates from other interfaces.
	IsPostfixExprContext()
}

type PostfixExprContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func (*PostfixExprContext) IsPostfixExprContext() {}

func (s *PostfixExprContext) GetParser() antlr.Parser { return s.parser }

func (s *PostfixExprContext) PrimaryExpr() IPrimaryExprContext {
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

func (s *PostfixExprContext) AllExpressionAccessIdent() []IExpressionAccessIdentContext {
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

func (s *PostfixExprContext) ExpressionAccessIdent(i int) IExpressionAccessIdentContext {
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

func (s *PostfixExprContext) AllLBRACK() []antlr.TerminalNode {
	return s.GetTokens(dmlParserLBRACK)
}

func (s *PostfixExprContext) LBRACK(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserLBRACK, i)
}

func (s *PostfixExprContext) AllExpression() []IExpressionContext {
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

func (s *PostfixExprContext) Expression(i int) IExpressionContext {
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

func (s *PostfixExprContext) AllRBRACK() []antlr.TerminalNode {
	return s.GetTokens(dmlParserRBRACK)
}

func (s *PostfixExprContext) RBRACK(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserRBRACK, i)
}

func (s *PostfixExprContext) AllLPAREN() []antlr.TerminalNode {
	return s.GetTokens(dmlParserLPAREN)
}

func (s *PostfixExprContext) LPAREN(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserLPAREN, i)
}

func (s *PostfixExprContext) AllRPAREN() []antlr.TerminalNode {
	return s.GetTokens(dmlParserRPAREN)
}

func (s *PostfixExprContext) RPAREN(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserRPAREN, i)
}

func (s *PostfixExprContext) AllINC() []antlr.TerminalNode {
	return s.GetTokens(dmlParserINC)
}

func (s *PostfixExprContext) INC(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserINC, i)
}

func (s *PostfixExprContext) AllDEC() []antlr.TerminalNode {
	return s.GetTokens(dmlParserDEC)
}

func (s *PostfixExprContext) DEC(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserDEC, i)
}

func (s *PostfixExprContext) AllDOT() []antlr.TerminalNode {
	return s.GetTokens(dmlParserDOT)
}

func (s *PostfixExprContext) DOT(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserDOT, i)
}

func (s *PostfixExprContext) AllARROW() []antlr.TerminalNode {
	return s.GetTokens(dmlParserARROW)
}

func (s *PostfixExprContext) ARROW(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserARROW, i)
}

func (s *PostfixExprContext) AllBitSlice() []IBitSliceContext {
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

func (s *PostfixExprContext) BitSlice(i int) IBitSliceContext {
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

func (s *PostfixExprContext) AllSingleInitializerArray() []ISingleInitializerArrayContext {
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

func (s *PostfixExprContext) SingleInitializerArray(i int) ISingleInitializerArrayContext {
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

func (s *PostfixExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PostfixExprContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *PostfixExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterPostfixExpr(s)
	}
}

func (s *PostfixExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitPostfixExpr(s)
	}
}

func NewEmptyPostfixExprContext() *PostfixExprContext {
	var p = new(PostfixExprContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = dmlParserRULE_postfixExpr
	return p
}

func InitEmptyPostfixExprContext(p *PostfixExprContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = dmlParserRULE_postfixExpr
}

func NewPostfixExprContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *PostfixExprContext {
	var p = new(PostfixExprContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = dmlParserRULE_postfixExpr

	return p
}
