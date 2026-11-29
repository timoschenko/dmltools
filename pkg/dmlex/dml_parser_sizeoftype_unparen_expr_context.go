// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

type SizeoftypeUnparenExprContext struct {
	UnaryExprContext
}

func (s *SizeoftypeUnparenExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *SizeoftypeUnparenExprContext) SIZEOFTYPE() antlr.TerminalNode {
	return s.GetToken(dmlParserSIZEOFTYPE, 0)
}

func (s *SizeoftypeUnparenExprContext) Ctypedecl() ICtypedeclContext {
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

func (s *SizeoftypeUnparenExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterSizeoftypeUnparenExpr(s)
	}
}

func (s *SizeoftypeUnparenExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitSizeoftypeUnparenExpr(s)
	}
}

func NewSizeoftypeUnparenExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *SizeoftypeUnparenExprContext {
	var p = new(SizeoftypeUnparenExprContext)

	InitEmptyUnaryExprContext(&p.UnaryExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*UnaryExprContext))

	return p
}
