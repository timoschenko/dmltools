// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

// ITypeofExprContext is an interface to support dynamic dispatch.
type ITypeofExprContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser
	// IsTypeofExprContext differentiates from other interfaces.
	IsTypeofExprContext()
}

type TypeofExprContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
}

func (*TypeofExprContext) IsTypeofExprContext() {}

func (s *TypeofExprContext) GetParser() antlr.Parser { return s.parser }

func (s *TypeofExprContext) CopyAll(ctx *TypeofExprContext) {
	s.CopyFrom(&ctx.BaseParserRuleContext)
}

func (s *TypeofExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *TypeofExprContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func NewEmptyTypeofExprContext() *TypeofExprContext {
	var p = new(TypeofExprContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = dmlParserRULE_typeofExpr
	return p
}

func InitEmptyTypeofExprContext(p *TypeofExprContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = dmlParserRULE_typeofExpr
}

func NewTypeofExprContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *TypeofExprContext {
	var p = new(TypeofExprContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = dmlParserRULE_typeofExpr

	return p
}
