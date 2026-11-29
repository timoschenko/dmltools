// Code generated from ./dml.g4 by ANTLR 4.13.2. DO NOT EDIT.

package dmlex

import (
	"github.com/antlr4-go/antlr/v4"
)

// IRelationalExprContext is an interface to support dynamic dispatch.
type IRelationalExprContext interface {
	antlr.ParserRuleContext

	// GetParser returns the parser.
	GetParser() antlr.Parser

	// GetOp returns the op token.
	GetOp() antlr.Token

	// SetOp sets the op token.
	SetOp(antlr.Token)

	// Getter signatures
	AllShiftExpr() []IShiftExprContext
	ShiftExpr(i int) IShiftExprContext
	AllLT() []antlr.TerminalNode
	LT(i int) antlr.TerminalNode
	AllGT() []antlr.TerminalNode
	GT(i int) antlr.TerminalNode
	AllLE() []antlr.TerminalNode
	LE(i int) antlr.TerminalNode
	AllGE() []antlr.TerminalNode
	GE(i int) antlr.TerminalNode

	// IsRelationalExprContext differentiates from other interfaces.
	IsRelationalExprContext()
}

type RelationalExprContext struct {
	antlr.BaseParserRuleContext
	parser antlr.Parser
	op     antlr.Token
}

func (*RelationalExprContext) IsRelationalExprContext() {}

func (s *RelationalExprContext) GetParser() antlr.Parser { return s.parser }

func (s *RelationalExprContext) GetOp() antlr.Token { return s.op }

func (s *RelationalExprContext) SetOp(v antlr.Token) { s.op = v }

func (s *RelationalExprContext) AllShiftExpr() []IShiftExprContext {
	children := s.GetChildren()
	len := 0
	for _, ctx := range children {
		if _, ok := ctx.(IShiftExprContext); ok {
			len++
		}
	}

	tst := make([]IShiftExprContext, len)
	i := 0
	for _, ctx := range children {
		if t, ok := ctx.(IShiftExprContext); ok {
			tst[i] = t.(IShiftExprContext)
			i++
		}
	}

	return tst
}

func (s *RelationalExprContext) ShiftExpr(i int) IShiftExprContext {
	var t antlr.RuleContext
	j := 0
	for _, ctx := range s.GetChildren() {
		if _, ok := ctx.(IShiftExprContext); ok {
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

	return t.(IShiftExprContext)
}

func (s *RelationalExprContext) AllLT() []antlr.TerminalNode {
	return s.GetTokens(dmlParserLT)
}

func (s *RelationalExprContext) LT(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserLT, i)
}

func (s *RelationalExprContext) AllGT() []antlr.TerminalNode {
	return s.GetTokens(dmlParserGT)
}

func (s *RelationalExprContext) GT(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserGT, i)
}

func (s *RelationalExprContext) AllLE() []antlr.TerminalNode {
	return s.GetTokens(dmlParserLE)
}

func (s *RelationalExprContext) LE(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserLE, i)
}

func (s *RelationalExprContext) AllGE() []antlr.TerminalNode {
	return s.GetTokens(dmlParserGE)
}

func (s *RelationalExprContext) GE(i int) antlr.TerminalNode {
	return s.GetToken(dmlParserGE, i)
}

func (s *RelationalExprContext) GetRuleContext() antlr.RuleContext {
	return s
}

func (s *RelationalExprContext) ToStringTree(ruleNames []string, recog antlr.Recognizer) string {
	return antlr.TreesStringTree(s, ruleNames, recog)
}

func (s *RelationalExprContext) EnterRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.EnterRelationalExpr(s)
	}
}

func (s *RelationalExprContext) ExitRule(listener antlr.ParseTreeListener) {
	if listenerT, ok := listener.(dmlListener); ok {
		listenerT.ExitRelationalExpr(s)
	}
}

func NewEmptyRelationalExprContext() *RelationalExprContext {
	var p = new(RelationalExprContext)
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = dmlParserRULE_relationalExpr
	return p
}

func InitEmptyRelationalExprContext(p *RelationalExprContext) {
	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, nil, -1)
	p.RuleIndex = dmlParserRULE_relationalExpr
}

func NewRelationalExprContext(parser antlr.Parser, parent antlr.ParserRuleContext, invokingState int) *RelationalExprContext {
	var p = new(RelationalExprContext)

	antlr.InitBaseParserRuleContext(&p.BaseParserRuleContext, parent, invokingState)

	p.parser = parser
	p.RuleIndex = dmlParserRULE_relationalExpr

	return p
}
