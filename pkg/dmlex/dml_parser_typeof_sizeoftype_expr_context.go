// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

type TypeofSizeoftypeExprContext struct {
	TypeofExprContext
}

func (s *TypeofSizeoftypeExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TypeofSizeoftypeExprContext) SIZEOFTYPE() antlr.TerminalNode {
	return s.GetToken(dmlParserSIZEOFTYPE, 0)
}

func (s *TypeofSizeoftypeExprContext) Ctypedecl() ICtypedeclContext {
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

func (s *TypeofSizeoftypeExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterTypeofSizeoftypeExpr(s)
	}
}

func (s *TypeofSizeoftypeExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitTypeofSizeoftypeExpr(s)
	}
}

func NewTypeofSizeoftypeExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *TypeofSizeoftypeExprContext {
	var p = new(TypeofSizeoftypeExprContext)

	InitEmptyTypeofExprContext(&p.TypeofExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*TypeofExprContext))

	return p
}
