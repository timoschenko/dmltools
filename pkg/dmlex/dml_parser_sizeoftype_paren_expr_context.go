// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

type SizeoftypeParenExprContext struct {
	PrimaryExprContext
}

func (s *SizeoftypeParenExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SizeoftypeParenExprContext) SIZEOFTYPE() antlr.TerminalNode {
	return s.GetToken(dmlParserSIZEOFTYPE, 0)
}

func (s *SizeoftypeParenExprContext) LPAREN() antlr.TerminalNode {
	return s.GetToken(dmlParserLPAREN, 0)
}

func (s *SizeoftypeParenExprContext) Ctypedecl() ICtypedeclContext {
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

func (s *SizeoftypeParenExprContext) RPAREN() antlr.TerminalNode {
	return s.GetToken(dmlParserRPAREN, 0)
}

func (s *SizeoftypeParenExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterSizeoftypeParenExpr(s)
	}
}

func (s *SizeoftypeParenExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitSizeoftypeParenExpr(s)
	}
}

func NewSizeoftypeParenExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SizeoftypeParenExprContext {
	var p = new(SizeoftypeParenExprContext)

	InitEmptyPrimaryExprContext(&p.PrimaryExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*PrimaryExprContext))

	return p
}
