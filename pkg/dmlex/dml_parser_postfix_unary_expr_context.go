// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

type PostfixUnaryExprContext struct {
	UnaryExprContext
}

func (s *PostfixUnaryExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *PostfixUnaryExprContext) PostfixExpr() IPostfixExprContext {
	var t antlr.RuleContext
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IPostfixExprContext); ok {
			t = ctx.(antlr.RuleContext)
			break
		}
	}

	if t == nil {
		return nil
	}

	return t.(IPostfixExprContext)
}

func (s *PostfixUnaryExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterPostfixUnaryExpr(s)
	}
}

func (s *PostfixUnaryExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitPostfixUnaryExpr(s)
	}
}

func NewPostfixUnaryExprContext(parser antlr.Parser, ctx antlr.ParserRuleContext) *PostfixUnaryExprContext {
	var p = new(PostfixUnaryExprContext)

	InitEmptyUnaryExprContext(&p.UnaryExprContext)
	p.parser = parser
	p.CopyAll(ctx.(*UnaryExprContext))

	return p
}
