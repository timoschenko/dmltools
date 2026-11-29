// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package printer

import (
	"fmt"
	"slices"

	"github.com/timoschenko/dmltools/pkg/dmlex"
	"github.com/timoschenko/dmltools/pkg/printer/format"

	"github.com/antlr4-go/antlr/v4"
)

type rootOrNested int8

const (
	rootNode rootOrNested = iota
	nestedNode
)

// g4-tag: expression
func (p *Printer) printExpression(node dmlex.IExpressionContext) error {
	if node == nil {
		return nil
	}

	p.newContext(p.settings.ExpressionDefaults())
	defer p.freeContext()

	return p.printExpressionRaw(node, rootNode)
}

func (p *Printer) printExpressionRaw(
	node antlr.Tree,
	rn rootOrNested,
) error {
	if node == nil {
		return nil
	}

	switch n := node.(type) {
	case dmlex.IExpressionContext:
		if len(n.GetChildren()) == 1 {
			return p.printExpressionRaw(n.GetChildren()[0], rn)
		}
		return p.printTernaryExpr(n, rn)
	case dmlex.ILogicalOrExprContext,
		dmlex.ILogicalAndExprContext,
		dmlex.IBitwiseOrExprContext,
		dmlex.IBitwiseXorExprContext,
		dmlex.IBitwiseAndExprContext,
		dmlex.IEqualityExprContext,
		dmlex.IRelationalExprContext,
		dmlex.IShiftExprContext,
		dmlex.IAdditiveExprContext,
		dmlex.IMultiplicativeExprContext:
		if len(n.GetChildren()) == 1 {
			return p.printExpressionRaw(n.GetChildren()[0], rn)
		}
		return p.printBinaryExpr(n, rn)
	case *dmlex.PostfixUnaryExprContext:
		return p.printExpressionRaw(n.PostfixExpr(), rn)
	case *dmlex.PrefixUnaryExprContext, *dmlex.TypeofPrefixExprContext:
		return p.printPrefixUnaryExpr(n, rn)
	case *dmlex.SizeoftypeUnparenExprContext,
		*dmlex.TypeofSizeoftypeExprContext,
		*dmlex.SizeoftypeParenExprContext,
		*dmlex.StringifyExprContext:
		return p.printBuiltinUnaryExpr(n, rn)
	case *dmlex.NewExprContext, *dmlex.TypeofNewExprContext:
		return p.printNewExpr(n, rn)
	case dmlex.IPostfixExprContext, *dmlex.TypeofPostfixExprContext:
		if len(n.GetChildren()) == 1 {
			return p.printExpressionRaw(n.GetChildren()[0], rn)
		}
		return p.printPostfixExpr(n, rn)
	case *dmlex.CastExprContext:
		return p.printCastExpr(n, rn)
	case *dmlex.EachExprContext:
		return p.printEachExpr(n, rn)
	case *dmlex.ParenExprContext:
		return p.printParenExpr(n, rn)
	case *dmlex.ArrayLiteralExprContext:
		return p.printArrayLiteralExpr(n, rn)
	case *dmlex.LiteralAtomContext:
		return p.printLiteralAtom(n, rn)
	default:
		panic("unreachable: " + fmt.Sprintf("%T", n))
	}
}

// g4-tag: prefixUnaryExpr
// g4-tag: typeofPrefixExpr
func (p *Printer) printPrefixUnaryExpr(
	node antlr.Tree,
	rn rootOrNested,
) error {
	children := node.GetChildren()
	if len(children) > 0 {
		if opNode, ok := children[0].(antlr.TerminalNode); ok {
			switch dmlex.GetTokenType(opNode.GetSymbol()) {
			case dmlex.TokenSizeof, dmlex.TokenDefined:
				return p.printBuiltinUnaryExpr(node, rn)
			}
		}
	}
	return p.printUnaryExpr(node, rn)
}

// g4: literalAtom
// g4: expressionIdent
func (p *Printer) printLiteralAtom(
	node antlr.Tree,
	rn rootOrNested,
) error {
	children := node.GetChildren()
	for _, rawChild := range children {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			assertLazy(
				func() bool { return false },
				"no terminal nodes expected",
			)
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.IExpressionContext: // TODO: Unwrap here to avoid recursion
			if err := p.printExpressionRaw(child, rn); err != nil {
				return err
			}

		case dmlex.IExpressionIdentContext:
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

//go:inline
func formatUnaryPost(flag format.FormatFlag) format.FormatFlag {
	return flag.
		WithSeparatorBefore(format.SepNone).
		WithSeparatorBeforePriority(format.PriorityHigh)
}

//go:inline
func formatUnaryPre(flag format.FormatFlag) format.FormatFlag {
	return flag.
		WithSeparatorAfter(format.SepNone).
		WithSeparatorAfterPriority(format.PriorityHigh)
}

// g4-tag: prefixUnaryExpr
func (p *Printer) printUnaryExpr(
	node antlr.Tree,
	rn rootOrNested,
) error {
	endGroup := p.LayoutEngine.BeginWrapGroup("UnaryExpr")
	defer endGroup()

	formatFn := formatUnaryPre

	children := node.GetChildren()
	if ensureSpaceForUnaryExpr_Workaround(children) {
		formatFn = formatUnaryPreSpace
	}

	for _, rawChild := range children {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			assertLazy(func() bool {
				switch dmlex.GetTokenType(child.GetSymbol()) {
				case dmlex.TokenInc,
					dmlex.TokenDec,
					dmlex.TokenSub,
					dmlex.TokenAdd,
					dmlex.TokenBang,
					dmlex.TokenTilde,
					dmlex.TokenBitand,
					dmlex.TokenMul:
					return true
				}
				return false
			}, "token is not supported")
			if err := p.pushTokenWithCustomFormat(child, formatFn); err != nil {
				return err
			}
		case dmlex.IUnaryExprContext, dmlex.ITypeofExprContext:
			if err := p.printExpressionRaw(child, rn); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

//go:inline
func isSameBinaryExprType(a, b antlr.Tree) bool {
	switch a.(type) {
	case *dmlex.MultiplicativeExprContext:
		_, ok := b.(*dmlex.MultiplicativeExprContext)
		return ok
	case *dmlex.AdditiveExprContext:
		_, ok := b.(*dmlex.AdditiveExprContext)
		return ok
	case *dmlex.ShiftExprContext:
		_, ok := b.(*dmlex.ShiftExprContext)
		return ok
	case *dmlex.RelationalExprContext:
		_, ok := b.(*dmlex.RelationalExprContext)
		return ok
	case *dmlex.EqualityExprContext:
		_, ok := b.(*dmlex.EqualityExprContext)
		return ok
	case *dmlex.BitwiseAndExprContext:
		_, ok := b.(*dmlex.BitwiseAndExprContext)
		return ok
	case *dmlex.BitwiseXorExprContext:
		_, ok := b.(*dmlex.BitwiseXorExprContext)
		return ok
	case *dmlex.BitwiseOrExprContext:
		_, ok := b.(*dmlex.BitwiseOrExprContext)
		return ok
	case *dmlex.LogicalAndExprContext:
		_, ok := b.(*dmlex.LogicalAndExprContext)
		return ok
	case *dmlex.LogicalOrExprContext:
		_, ok := b.(*dmlex.LogicalOrExprContext)
		return ok
	default:
		return false
	}
}

// g4-tag: logicalOrExpr, logicalAndExpr, bitwiseOrExpr, bitwiseXorExpr, bitwiseAndExpr, equalityExpr, relationalExpr, shiftExpr, additiveExpr, multiplicativeExpr
func (p *Printer) printBinaryExpr(
	node antlr.Tree,
	rn rootOrNested,
) error {
	if rn == rootNode {
		endGroup := p.LayoutEngine.BeginWrapGroup("BinaryExpr")
		defer endGroup()
	}

	stack := make([]antlr.Tree, 0, 16)
	for _, nestedChild := range slices.Backward(node.GetChildren()) {
		stack = append(stack, nestedChild)
	}

	for len(stack) > 0 {
		lastIdx := len(stack) - 1
		rawChild := stack[lastIdx]
		stack = stack[:lastIdx]

		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			assertLazy(func() bool {
				switch dmlex.GetTokenType(child.GetSymbol()) {
				case dmlex.TokenMul,
					dmlex.TokenDiv,
					dmlex.TokenMod,
					dmlex.TokenAdd,
					dmlex.TokenSub,
					dmlex.TokenLshift,
					dmlex.TokenRshift,
					dmlex.TokenLt,
					dmlex.TokenGt,
					dmlex.TokenLe,
					dmlex.TokenGe,
					dmlex.TokenEqual,
					dmlex.TokenNotequal,
					dmlex.TokenBitand,
					dmlex.TokenCaret,
					dmlex.TokenBitor,
					dmlex.TokenAnd,
					dmlex.TokenOr:
					return true
				}
				return false
			}, "token is not supported")
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.ILogicalOrExprContext,
			dmlex.ILogicalAndExprContext,
			dmlex.IBitwiseOrExprContext,
			dmlex.IBitwiseXorExprContext,
			dmlex.IBitwiseAndExprContext,
			dmlex.IEqualityExprContext,
			dmlex.IRelationalExprContext,
			dmlex.IShiftExprContext,
			dmlex.IAdditiveExprContext,
			dmlex.IMultiplicativeExprContext,
			dmlex.IUnaryExprContext:
			if isSameBinaryExprType(node, child) {
				for _, nestedChild := range slices.Backward(
					child.GetChildren(),
				) {
					stack = append(stack, nestedChild)
				}
			} else {
				if err := p.printExpressionRaw(child, rootNode); err != nil {
					return err
				}
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

func (p *Printer) printTernaryExpr(
	node antlr.Tree,
	rn rootOrNested,
) error {
	if rn == rootNode {
		endGroup := p.LayoutEngine.BeginWrapGroup("TernaryExpr")
		defer endGroup()
	}

	var endSoftWrap func()
	defer func() {
		if endSoftWrap != nil {
			endSoftWrap()
		}
	}()

	children := node.GetChildren()
	for _, rawChild := range children {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			tt := dmlex.GetTokenType(child.GetSymbol())
			assertLazy(func() bool {
				switch tt {
				case dmlex.TokenQuestion,
					dmlex.TokenColon,
					dmlex.TokenAltQuestion,
					dmlex.TokenAltColon:
					return true
				}
				return false
			}, "token is not supported")
			if rn == rootNode && endSoftWrap == nil &&
				(tt == dmlex.TokenQuestion || tt == dmlex.TokenAltQuestion) {
				endSoftWrap = p.LayoutEngine.BeginSoftIndent()
			}
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.ILogicalOrExprContext:
			if err := p.printExpressionRaw(child, rootNode); err != nil {
				return err
			}
		case dmlex.IExpressionContext:
			childRn := rootNode
			if len(child.GetChildren()) > 1 {
				childRn = nestedNode
			}
			if err := p.printExpressionRaw(child, childRn); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

func (p *Printer) printParenExpr(
	node antlr.Tree,
	_ rootOrNested,
) error {
	endGroup := p.LayoutEngine.BeginWrapGroup("ParenExpr")
	defer endGroup()

	children := node.GetChildren()
	for _, rawChild := range children {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			assertLazy(func() bool {
				switch dmlex.GetTokenType(child.GetSymbol()) {
				case dmlex.TokenLparen, dmlex.TokenRparen:
					return true
				}
				return false
			}, "token is not supported")
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.IExpressionContext:
			if err := p.printExpressionRaw(child, rootNode); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

// g4-tag: prefixUnaryExpr (sizeof, defined), sizeoftypeUnparenExpr, sizeoftypeParenExpr, stringifyExpr
func (p *Printer) printBuiltinUnaryExpr(
	node antlr.Tree,
	rn rootOrNested,
) error {
	// FIXME: Root detection might be needed here (previously used `isRoot` workaround).
	endGroup := p.LayoutEngine.BeginWrapGroup("BuiltinUnaryExpr")
	defer endGroup()

	children := node.GetChildren()
	for _, rawChild := range children {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			assertLazy(func() bool {
				switch dmlex.GetTokenType(child.GetSymbol()) {
				case dmlex.TokenSizeof,
					dmlex.TokenSizeoftype,
					dmlex.TokenDefined,
					dmlex.TokenStringify,
					dmlex.TokenLparen,
					dmlex.TokenRparen:
					return true
				}
				return false
			}, "token is not supported")
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.IUnaryExprContext,
			dmlex.ITypeofExprContext,
			dmlex.IExpressionContext:
			if err := p.printExpressionRaw(child, rn); err != nil {
				return err
			}
		case dmlex.ICtypedeclContext:
			if err := p.printCtypedecl(child); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

type postfixKind int8

const (
	postfixMemberAccess postfixKind = iota
	postfixArrayAccess
	postfixBitSlice
	postfixCall
	postfixIncDec
)

type postfixSegment struct {
	kind  postfixKind
	nodes []antlr.Tree
}

// g4-tag: postfixExpr
// g4-tag: typeofPostfixExpr
func (p *Printer) printPostfixExpr(
	node antlr.Tree,
	rn rootOrNested,
) error {
	children := node.GetChildren()
	if len(children) == 0 {
		return nil
	}

	primary, segments := splitPostfixSegments(children)
	return p.printWithPostfixSegments(
		segments,
		func() error {
			if primary == nil {
				return nil
			}
			return p.printExpressionRaw(primary, rn)
		},
		rn,
	)
}

func (p *Printer) printWithPostfixSegments(
	segments []postfixSegment,
	printBase func() error,
	rn rootOrNested,
) error {
	closers := make([]func(), len(segments))
	defer func() {
		for _, closeFn := range closers {
			if closeFn != nil {
				closeFn()
			}
		}
	}()

	for i, seg := range slices.Backward(segments) {
		closerIdx := len(segments) - 1 - i
		closers[closerIdx] = p.beginPostfixSegmentGroup(seg.kind)
	}

	if err := printBase(); err != nil {
		return err
	}

	for i, seg := range segments {
		if err := p.printPostfixSegment(seg, rn); err != nil {
			return err
		}
		closerIdx := len(segments) - 1 - i
		closers[closerIdx]()
		closers[closerIdx] = nil
	}

	return nil
}

func splitPostfixSegments(
	children []antlr.Tree,
) (antlr.Tree, []postfixSegment) {
	if len(children) == 0 {
		return nil, nil
	}

	var primary antlr.Tree
	start := 0
	if _, ok := children[0].(dmlex.IPrimaryExprContext); ok {
		primary = children[0]
		start = 1
	}

	segments := make([]postfixSegment, 0, 4)
	for i := start; i < len(children); {
		tokNode, ok := children[i].(antlr.TerminalNode)
		if !ok {
			i++
			continue
		}
		tt := dmlex.GetTokenType(tokNode.GetSymbol())
		switch tt {
		case dmlex.TokenDot, dmlex.TokenArrow:
			end := min(i+2, len(children))
			segments = append(segments, postfixSegment{
				kind:  postfixMemberAccess,
				nodes: children[i:end],
			})
			i = end
		case dmlex.TokenLbrack:
			kind := postfixArrayAccess
			j := i + 1
			for j < len(children) {
				if _, hasSlice := children[j].(dmlex.IBitSliceContext); hasSlice {
					kind = postfixBitSlice
				}
				if endTok, isTerm := children[j].(antlr.TerminalNode); isTerm &&
					dmlex.GetTokenType(
						endTok.GetSymbol(),
					) == dmlex.TokenRbrack {
					j++
					break
				}
				j++
			}
			segments = append(segments, postfixSegment{
				kind:  kind,
				nodes: children[i:j],
			})
			i = j
		case dmlex.TokenLparen:
			j := i + 1
			for j < len(children) {
				if endTok, isTerm := children[j].(antlr.TerminalNode); isTerm &&
					dmlex.GetTokenType(
						endTok.GetSymbol(),
					) == dmlex.TokenRparen {
					j++
					break
				}
				j++
			}
			segments = append(segments, postfixSegment{
				kind:  postfixCall,
				nodes: children[i:j],
			})
			i = j
		case dmlex.TokenInc, dmlex.TokenDec:
			segments = append(segments, postfixSegment{
				kind:  postfixIncDec,
				nodes: children[i : i+1],
			})
			i++
		default:
			panic(
				"unreachable: splitPostfixSegments token " +
					tokNode.GetText(),
			)
		}
	}

	return primary, segments
}

func (p *Printer) beginPostfixSegmentGroup(kind postfixKind) func() {
	switch kind {
	case postfixMemberAccess:
		return p.LayoutEngine.BeginGreedyGroup("MemberAccess")
	case postfixArrayAccess:
		return p.LayoutEngine.BeginWrapGroup("ArrayAccess")
	case postfixBitSlice:
		return p.LayoutEngine.BeginWrapGroup("BitSlice")
	case postfixCall:
		return p.LayoutEngine.BeginWrapGroup("FunctionCall")
	case postfixIncDec:
		return p.LayoutEngine.BeginWrapGroup("UnaryExpr")
	default:
		panic("unreachable: beginPostfixSegmentGroup")
	}
}

func (p *Printer) printPostfixSegment(
	seg postfixSegment,
	rn rootOrNested,
) error {
	switch seg.kind {
	case postfixMemberAccess:
		return p.printPostfixMemberAccess(seg.nodes)
	case postfixArrayAccess:
		return p.printPostfixArrayAccess(seg.nodes, rn)
	case postfixBitSlice:
		return p.printPostfixBitSlice(seg.nodes, rn)
	case postfixCall:
		return p.printPostfixCall(seg.nodes)
	case postfixIncDec:
		tok := seg.nodes[0].(antlr.TerminalNode)
		return p.pushTokenWithCustomFormat(tok, formatUnaryPost)
	default:
		panic("unreachable: printPostfixSegment")
	}
}

func (p *Printer) printPostfixMemberAccess(nodes []antlr.Tree) error {
	for _, rawChild := range nodes {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			assertLazy(func() bool {
				switch dmlex.GetTokenType(child.GetSymbol()) {
				case dmlex.TokenDot, dmlex.TokenArrow:
					return true
				}
				return false
			}, "token is not supported")
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.IExpressionAccessIdentContext:
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

func (p *Printer) printPostfixArrayAccess(
	nodes []antlr.Tree,
	rn rootOrNested,
) error {
	for _, rawChild := range nodes {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			assertLazy(func() bool {
				switch dmlex.GetTokenType(child.GetSymbol()) {
				case dmlex.TokenLbrack, dmlex.TokenRbrack:
					return true
				}
				return false
			}, "token is not supported")
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.IExpressionContext:
			if err := p.printExpressionRaw(child, rn); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

func (p *Printer) printPostfixBitSlice(
	nodes []antlr.Tree,
	rn rootOrNested,
) error {
	overrides := map[dmlex.TokenType]format.FormatFlag{
		dmlex.TokenColon: p.context.GetFormatFlag(dmlex.TokenColon).
			WithSeparatorBefore(format.SepNone).
			WithSeparatorBeforePriority(format.PriorityAboveNormal).
			WithSeparatorAfter(format.SepNone).
			WithSeparatorAfterPriority(format.PriorityAboveNormal).
			WithBreakBeforePriority(format.PriorityLowest).
			WithBreakAfterPriority(format.PriorityLowest),
		dmlex.TokenComma: p.context.GetFormatFlag(dmlex.TokenComma).
			WithSeparatorBefore(format.SepNone).
			WithSeparatorAfter(format.SepSpace).
			// no wrapping in slice [12:21, le]
			WithSeparatorPriority(format.PriorityHigh),
		dmlex.TokenLbrack: p.context.GetFormatFlag(dmlex.TokenLbrack).
			WithSeparatorBefore(format.SepNone).
			WithSeparatorBeforePriority(format.PriorityAboveHighest),
	}
	p.newContext(format.NewTokenMap(overrides))
	defer p.freeContext()

	for _, rawChild := range nodes {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			assertLazy(func() bool {
				switch dmlex.GetTokenType(child.GetSymbol()) {
				case dmlex.TokenLbrack, dmlex.TokenRbrack:
					return true
				}
				return false
			}, "token is not supported")
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.IExpressionContext:
			if err := p.printExpressionRaw(child, rn); err != nil {
				return err
			}
		case dmlex.IBitSliceContext:
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

func (p *Printer) printPostfixCall(nodes []antlr.Tree) error {
	hasArgs := false
	for _, rawChild := range nodes {
		if _, ok := rawChild.(dmlex.ISingleInitializerArrayContext); ok {
			hasArgs = true
			break
		}
	}
	if hasArgs {
		endGroup := p.LayoutEngine.BeginWrapGroup("ArgumentsList")
		defer endGroup()
	}

	for _, rawChild := range nodes {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			assertLazy(func() bool {
				switch dmlex.GetTokenType(child.GetSymbol()) {
				case dmlex.TokenLparen, dmlex.TokenRparen:
					return true
				}
				return false
			}, "token is not supported")
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.ISingleInitializerArrayContext:
			if err := p.printSingleInitializerArray(child); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

// g4: tuple_literal
// g4: expression_list
// g4: expression_list_ntc_nonempty
func (p *Printer) printExpression_listExpr(
	node antlr.Tree,
	_ rootOrNested,
) error {
	stack := make([]antlr.Tree, 0, 16)
	for _, nestedChild := range slices.Backward(node.GetChildren()) {
		stack = append(stack, nestedChild)
	}
	for len(stack) > 0 {
		lastIdx := len(stack) - 1
		rawChild := stack[lastIdx]
		stack = stack[:lastIdx]

		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			tt := dmlex.GetTokenType(child.GetSymbol())
			assertLazy(func() bool {
				switch tt {
				case dmlex.TokenComma, dmlex.TokenLparen, dmlex.TokenRparen:
					return true
				}
				return false
			}, "token is not supported")
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.IExpressionContext:
			if err := p.printExpression(child); err != nil {
				return err
			}
		case dmlex.ITuple_literalContext,
			dmlex.IExpression_listContext,
			dmlex.IExpression_list_ntc_nonemptyContext:
			// Iterates in reverse, appending so the first child stays on top
			for _, nestedChild := range slices.Backward(child.GetChildren()) {
				stack = append(stack, nestedChild)
			}
		}
	}

	return nil
}

func (p *Printer) printArrayLiteralExpr(
	node antlr.Tree,
	rn rootOrNested,
) error {
	endGroup := p.LayoutEngine.BeginWrapGroup("ArrayLiteral")
	defer func() {
		if endGroup != nil {
			endGroup()
		}
	}()

	var endElementsGroup func()
	defer func() {
		if endElementsGroup != nil {
			endElementsGroup()
		}
	}()

	hasNested := hasNestedArrayLiteral_Workaround(node)

	children := node.GetChildren()
	for _, rawChild := range children {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			tt := dmlex.GetTokenType(child.GetSymbol())
			assertLazy(func() bool {
				switch tt {
				case dmlex.TokenLbrack, dmlex.TokenRbrack:
					return true
				}
				return false
			}, "token is not supported")
			if tt == dmlex.TokenRbrack {
				if endElementsGroup != nil {
					endElementsGroup()
					endElementsGroup = nil
				}
				rbrackIdx := TokenIndex(child.GetSymbol().GetTokenIndex())
				if err := p.pushTokenRange(rbrackIdx); err != nil {
					return err
				}
				if endGroup != nil {
					endGroup()
					endGroup = nil
				}
				rightiestIdx := p.gatherTokenIndexFromRightiest(
					child.GetSymbol(),
				)
				if rightiestIdx > rbrackIdx {
					if err := p.pushTokenRange(rightiestIdx); err != nil {
						return err
					}
				}
				continue
			}
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
			if tt == dmlex.TokenLbrack && endElementsGroup == nil {
				endElementsGroup = p.LayoutEngine.BeginWrapGroup(
					"arrayElements",
				)
				if hasNested {
					p.LayoutEngine.TriggerCurrentGroup()
				}
			}
		case dmlex.IExpressionContext:
			if err := p.printExpressionRaw(child, rn); err != nil {
				return err
			}

		case dmlex.IExpression_listContext:
			if err := p.printExpression_listExpr(child, rn); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

func (p *Printer) printEachExpr(
	node antlr.Tree,
	rn rootOrNested,
) error {
	endGroup := p.LayoutEngine.BeginWrapGroup("EachExpr")
	defer endGroup()

	children := node.GetChildren()
	for _, rawChild := range children {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			assertLazy(func() bool {
				switch dmlex.GetTokenType(child.GetSymbol()) {
				case dmlex.TokenEach,
					dmlex.TokenIn,
					dmlex.TokenLparen,
					dmlex.TokenRparen:
					return true
				}
				return false
			}, "token is not supported")
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		case dmlex.IExpressionContext:
			if err := p.printExpressionRaw(child, rn); err != nil {
				return err
			}

		case dmlex.IObjidentContext:
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}

func splitNewExprChildren(
	children []antlr.Tree,
) ([]antlr.Tree, []postfixSegment) {
	tailStart := len(children)
	seenCtype := false
	for i, child := range children {
		if _, ok := child.(dmlex.ICtypedeclContext); ok {
			seenCtype = true
			tailStart = i + 1
			break
		}
	}
	if !seenCtype {
		return children, nil
	}
	_, segments := splitPostfixSegments(children[tailStart:])
	return children[:tailStart], segments
}

// g4-tag: newExpr
// g4-tag: typeofNewExpr
func (p *Printer) printNewExpr(
	node antlr.Tree,
	rn rootOrNested,
) error {
	prefix, segments := splitNewExprChildren(node.GetChildren())
	return p.printWithPostfixSegments(
		segments,
		func() error {
			endGroup := p.LayoutEngine.BeginWrapGroup("NewExpr")
			defer endGroup()

			for _, rawChild := range prefix {
				switch child := rawChild.(type) {
				case antlr.TerminalNode:
					assertLazy(func() bool {
						return dmlex.GetTokenType(
							child.GetSymbol(),
						) == dmlex.TokenNew
					}, "token is not supported")
					if err := p.pushTokenRangeFromRightiest(
						child,
					); err != nil {
						return err
					}
				case dmlex.ICtypedeclContext:
					if err := p.printCtypedecl(child); err != nil {
						return err
					}
				default:
					panic("unreachable: " + fmt.Sprintf("%T", child))
				}
			}
			return nil
		},
		rn,
	)
}

func (p *Printer) printCastExpr(
	node antlr.Tree,
	rn rootOrNested,
) error {
	endGroup := p.LayoutEngine.BeginWrapGroup("CastExpr")
	defer endGroup()

	var endArgsGroup func()
	defer func() {
		if endArgsGroup != nil {
			endArgsGroup()
		}
	}()

	children := node.GetChildren()
	for _, rawChild := range children {
		switch child := rawChild.(type) {
		case antlr.TerminalNode:
			tt := dmlex.GetTokenType(child.GetSymbol())
			assertLazy(func() bool {
				switch tt {
				case dmlex.TokenCast, dmlex.TokenLparen,
					dmlex.TokenComma, dmlex.TokenRparen:
					return true
				}
				return false
			}, "token is not supported")
			if tt == dmlex.TokenRparen && endArgsGroup != nil {
				endArgsGroup()
				endArgsGroup = nil
			}
			if err := p.pushTokenRangeFromRightiest(child); err != nil {
				return err
			}
			if tt == dmlex.TokenLparen && endArgsGroup == nil {
				endArgsGroup = p.LayoutEngine.BeginWrapGroup("castArgs")
			}
		case dmlex.IExpressionContext:
			if err := p.printExpressionRaw(child, rn); err != nil {
				return err
			}

		case dmlex.ICtypedeclContext:
			if err := p.printCtypedecl(child); err != nil {
				return err
			}
		default:
			panic("unreachable: " + fmt.Sprintf("%T", child))
		}
	}
	return nil
}
