// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

type PrefixUnaryExprContext struct {
	UnaryExprContext
	op antlr.Token
}

func (s *PrefixUnaryExprContext) GetOp() antlr.Token { return s.op }

func (s *PrefixUnaryExprContext) SetOp(v antlr.Token) { s.op = v }

func (s *PrefixUnaryExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PrefixUnaryExprContext) UnaryExpr() IUnaryExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IUnaryExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IUnaryExprContext)
}

func (s *PrefixUnaryExprContext) INC() antlr.TerminalNode {
	return s.GetToken(dmlParserINC, 0)
}

func (s *PrefixUnaryExprContext) DEC() antlr.TerminalNode {
	return s.GetToken(dmlParserDEC, 0)
}

func (s *PrefixUnaryExprContext) ADD() antlr.TerminalNode {
	return s.GetToken(dmlParserADD, 0)
}

func (s *PrefixUnaryExprContext) SUB() antlr.TerminalNode {
	return s.GetToken(dmlParserSUB, 0)
}

func (s *PrefixUnaryExprContext) BANG() antlr.TerminalNode {
	return s.GetToken(dmlParserBANG, 0)
}

func (s *PrefixUnaryExprContext) TILDE() antlr.TerminalNode {
	return s.GetToken(dmlParserTILDE, 0)
}

func (s *PrefixUnaryExprContext) BITAND() antlr.TerminalNode {
	return s.GetToken(dmlParserBITAND, 0)
}

func (s *PrefixUnaryExprContext) MUL() antlr.TerminalNode {
	return s.GetToken(dmlParserMUL, 0)
}

func (s *PrefixUnaryExprContext) SIZEOF() antlr.TerminalNode {
	return s.GetToken(dmlParserSIZEOF, 0)
}

func (s *PrefixUnaryExprContext) DEFINED() antlr.TerminalNode {
	return s.GetToken(dmlParserDEFINED, 0)
}

func (s *PrefixUnaryExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterPrefixUnaryExpr(s)
	}
}

func (s *PrefixUnaryExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitPrefixUnaryExpr(s)
	}
}

func NewPrefixUnaryExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PrefixUnaryExprContext {
	var p = new(PrefixUnaryExprContext)

	InitEmptyUnaryExprContext(&p.UnaryExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*UnaryExprContext))

	return p
}
