// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

type TypeofPrefixExprContext struct {
	TypeofExprContext
	op antlr.Token
}

func (s *TypeofPrefixExprContext) GetOp() antlr.Token { return s.op }

func (s *TypeofPrefixExprContext) SetOp(v antlr.Token) { s.op = v }

func (s *TypeofPrefixExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TypeofPrefixExprContext) TypeofExpr() ITypeofExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(ITypeofExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(ITypeofExprContext)
}

func (s *TypeofPrefixExprContext) INC() antlr.TerminalNode {
	return s.GetToken(dmlParserINC, 0)
}

func (s *TypeofPrefixExprContext) DEC() antlr.TerminalNode {
	return s.GetToken(dmlParserDEC, 0)
}

func (s *TypeofPrefixExprContext) ADD() antlr.TerminalNode {
	return s.GetToken(dmlParserADD, 0)
}

func (s *TypeofPrefixExprContext) SUB() antlr.TerminalNode {
	return s.GetToken(dmlParserSUB, 0)
}

func (s *TypeofPrefixExprContext) BANG() antlr.TerminalNode {
	return s.GetToken(dmlParserBANG, 0)
}

func (s *TypeofPrefixExprContext) TILDE() antlr.TerminalNode {
	return s.GetToken(dmlParserTILDE, 0)
}

func (s *TypeofPrefixExprContext) BITAND() antlr.TerminalNode {
	return s.GetToken(dmlParserBITAND, 0)
}

func (s *TypeofPrefixExprContext) MUL() antlr.TerminalNode {
	return s.GetToken(dmlParserMUL, 0)
}

func (s *TypeofPrefixExprContext) SIZEOF() antlr.TerminalNode {
	return s.GetToken(dmlParserSIZEOF, 0)
}

func (s *TypeofPrefixExprContext) DEFINED() antlr.TerminalNode {
	return s.GetToken(dmlParserDEFINED, 0)
}

func (s *TypeofPrefixExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterTypeofPrefixExpr(s)
	}
}

func (s *TypeofPrefixExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitTypeofPrefixExpr(s)
	}
}

func NewTypeofPrefixExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *TypeofPrefixExprContext {
	var p = new(TypeofPrefixExprContext)

	InitEmptyTypeofExprContext(&p.TypeofExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*TypeofExprContext))

	return p
}
