// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"github.com/antlr4-go/antlr/v4"
	"github.com/timoschenko/dmltools/pkg/dmlex"
)

func (b *builder) buildExprOrNil(ctx dmlex.IExpressionContext) Expr {
	if ctx == nil || b.mode != ParseFull {
		return nil
	}
	return b.buildExpression(ctx)
}

func (b *builder) buildExpression(ctx dmlex.IExpressionContext) Expr {
	if ctx == nil {
		return nil
	}
	if ctx.LogicalOrExpr() == nil {
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	}
	cond := b.buildLogicalOrExpr(ctx.LogicalOrExpr())
	exprs := ctx.AllExpression()
	if len(exprs) == 0 {
		return cond
	}
	var trueExpr, falseExpr Expr
	if len(exprs) >= 1 {
		trueExpr = b.buildExpression(exprs[0])
	}
	if len(exprs) >= 2 {
		falseExpr = b.buildExpression(exprs[1])
	}
	return &ternaryExpr{
		cond:      cond,
		trueExpr:  trueExpr,
		falseExpr: falseExpr,
		isPreproc: ctx.ALT_QUESTION() != nil,
		nodeSpan:  b.ruleSpan(ctx),
	}
}

func (b *builder) buildLeftAssocBinary(
	children []antlr.Tree,
	buildOp func(antlr.Tree) Expr,
) Expr {
	var acc Expr
	var pendingOp TokenKind

	for _, ch := range children {
		if tn, ok := ch.(antlr.TerminalNode); ok {
			pendingOp = mapTokenKind(dmlex.GetTokenType(tn.GetSymbol()))
			continue
		}
		rhs := buildOp(ch)
		if rhs == nil {
			continue
		}
		if acc == nil {
			acc = rhs
			continue
		}
		acc = &binaryExpr{
			left:     acc,
			op:       pendingOp,
			right:    rhs,
			nodeSpan: spanMerge(acc.Span(), rhs.Span()),
		}
		pendingOp = TokenUnknown
	}
	return acc
}

func (b *builder) buildLogicalOrExpr(ctx dmlex.ILogicalOrExprContext) Expr {
	if ctx == nil {
		return nil
	}
	res := b.buildLeftAssocBinary(ctx.GetChildren(), func(ch antlr.Tree) Expr {
		if sub, ok := ch.(dmlex.ILogicalAndExprContext); ok {
			return b.buildLogicalAndExpr(sub)
		}
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	})
	if res == nil {
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	}
	return res
}

func (b *builder) buildLogicalAndExpr(ctx dmlex.ILogicalAndExprContext) Expr {
	if ctx == nil {
		return nil
	}
	return b.buildLeftAssocBinary(ctx.GetChildren(), func(ch antlr.Tree) Expr {
		if sub, ok := ch.(dmlex.IBitwiseOrExprContext); ok {
			return b.buildBitwiseOrExpr(sub)
		}
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	})
}

func (b *builder) buildBitwiseOrExpr(ctx dmlex.IBitwiseOrExprContext) Expr {
	if ctx == nil {
		return nil
	}
	return b.buildLeftAssocBinary(ctx.GetChildren(), func(ch antlr.Tree) Expr {
		if sub, ok := ch.(dmlex.IBitwiseXorExprContext); ok {
			return b.buildBitwiseXorExpr(sub)
		}
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	})
}

func (b *builder) buildBitwiseXorExpr(ctx dmlex.IBitwiseXorExprContext) Expr {
	if ctx == nil {
		return nil
	}
	return b.buildLeftAssocBinary(ctx.GetChildren(), func(ch antlr.Tree) Expr {
		if sub, ok := ch.(dmlex.IBitwiseAndExprContext); ok {
			return b.buildBitwiseAndExpr(sub)
		}
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	})
}

func (b *builder) buildBitwiseAndExpr(ctx dmlex.IBitwiseAndExprContext) Expr {
	if ctx == nil {
		return nil
	}
	return b.buildLeftAssocBinary(ctx.GetChildren(), func(ch antlr.Tree) Expr {
		if sub, ok := ch.(dmlex.IEqualityExprContext); ok {
			return b.buildEqualityExpr(sub)
		}
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	})
}

func (b *builder) buildEqualityExpr(ctx dmlex.IEqualityExprContext) Expr {
	if ctx == nil {
		return nil
	}
	return b.buildLeftAssocBinary(ctx.GetChildren(), func(ch antlr.Tree) Expr {
		if sub, ok := ch.(dmlex.IRelationalExprContext); ok {
			return b.buildRelationalExpr(sub)
		}
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	})
}

func (b *builder) buildRelationalExpr(ctx dmlex.IRelationalExprContext) Expr {
	if ctx == nil {
		return nil
	}
	return b.buildLeftAssocBinary(ctx.GetChildren(), func(ch antlr.Tree) Expr {
		if sub, ok := ch.(dmlex.IShiftExprContext); ok {
			return b.buildShiftExpr(sub)
		}
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	})
}

func (b *builder) buildShiftExpr(ctx dmlex.IShiftExprContext) Expr {
	if ctx == nil {
		return nil
	}
	return b.buildLeftAssocBinary(ctx.GetChildren(), func(ch antlr.Tree) Expr {
		if sub, ok := ch.(dmlex.IAdditiveExprContext); ok {
			return b.buildAdditiveExpr(sub)
		}
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	})
}

func (b *builder) buildAdditiveExpr(ctx dmlex.IAdditiveExprContext) Expr {
	if ctx == nil {
		return nil
	}
	return b.buildLeftAssocBinary(ctx.GetChildren(), func(ch antlr.Tree) Expr {
		if sub, ok := ch.(dmlex.IMultiplicativeExprContext); ok {
			return b.buildMultiplicativeExpr(sub)
		}
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	})
}

func (b *builder) buildMultiplicativeExpr(
	ctx dmlex.IMultiplicativeExprContext,
) Expr {
	if ctx == nil {
		return nil
	}
	return b.buildLeftAssocBinary(ctx.GetChildren(), func(ch antlr.Tree) Expr {
		if sub, ok := ch.(dmlex.IUnaryExprContext); ok {
			return b.buildUnaryExpr(sub)
		}
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	})
}

func (b *builder) buildUnaryExpr(ctx dmlex.IUnaryExprContext) Expr {
	if ctx == nil {
		return nil
	}
	switch u := ctx.(type) {
	case *dmlex.PostfixUnaryExprContext:
		if u.PostfixExpr() == nil {
			return &badExpr{nodeSpan: b.ruleSpan(u)}
		}
		return b.buildPostfixExpr(u.PostfixExpr())
	case *dmlex.PrefixUnaryExprContext:
		op := TokenUnknown
		if u.GetOp() != nil {
			op = mapTokenKind(dmlex.GetTokenType(u.GetOp()))
		}
		return &unaryExpr{
			op:       op,
			x:        b.buildUnaryExpr(u.UnaryExpr()),
			nodeSpan: b.ruleSpan(u),
		}
	case *dmlex.SizeoftypeUnparenExprContext:
		return &sizeofTypeExpr{
			typ:      b.buildCtypedecl(u.Ctypedecl()),
			paren:    false,
			nodeSpan: b.ruleSpan(u),
		}
	case *dmlex.NewExprContext:
		base := Expr(&newExpr{
			typ:      b.buildCtypedecl(u.Ctypedecl()),
			nodeSpan: b.ruleSpan(u),
		})
		children := u.GetChildren()
		tailStart := len(children)
		for i, ch := range children {
			if ch == u.Ctypedecl() {
				tailStart = i + 1
				break
			}
		}
		return b.buildPostfixTail(base, children, tailStart)
	default:
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	}
}

func (b *builder) buildPostfixExpr(ctx dmlex.IPostfixExprContext) Expr {
	if ctx == nil {
		return nil
	}
	base := b.buildPrimaryExpr(ctx.PrimaryExpr())
	children := ctx.GetChildren()
	tailStart := 1
	if len(children) > 0 && children[0] != ctx.PrimaryExpr() {
		tailStart = len(children)
		for i, ch := range children {
			if ch == ctx.PrimaryExpr() {
				tailStart = i + 1
				break
			}
		}
	}
	return b.buildPostfixTail(base, children, tailStart)
}

func (b *builder) buildTypeofExpr(ctx dmlex.ITypeofExprContext) Expr {
	if ctx == nil || b.mode != ParseFull {
		return nil
	}
	switch u := ctx.(type) {
	case *dmlex.TypeofPostfixExprContext:
		base := b.buildPrimaryExpr(u.PrimaryExpr())
		children := u.GetChildren()
		tailStart := 1
		if len(children) > 0 && children[0] != u.PrimaryExpr() {
			tailStart = len(children)
			for i, ch := range children {
				if ch == u.PrimaryExpr() {
					tailStart = i + 1
					break
				}
			}
		}
		return b.buildPostfixTail(base, children, tailStart)
	case *dmlex.TypeofPrefixExprContext:
		op := TokenUnknown
		if u.GetOp() != nil {
			op = mapTokenKind(dmlex.GetTokenType(u.GetOp()))
		}
		return &unaryExpr{
			op:       op,
			x:        b.buildTypeofExpr(u.TypeofExpr()),
			nodeSpan: b.ruleSpan(u),
		}
	case *dmlex.TypeofSizeoftypeExprContext:
		return &sizeofTypeExpr{
			typ:      b.buildCtypedecl(u.Ctypedecl()),
			paren:    false,
			nodeSpan: b.ruleSpan(u),
		}
	case *dmlex.TypeofNewExprContext:
		base := Expr(&newExpr{
			typ:      b.buildCtypedecl(u.Ctypedecl()),
			nodeSpan: b.ruleSpan(u),
		})
		children := u.GetChildren()
		tailStart := len(children)
		for i, ch := range children {
			if ch == u.Ctypedecl() {
				tailStart = i + 1
				break
			}
		}
		return b.buildPostfixTail(base, children, tailStart)
	default:
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	}
}

func (b *builder) buildPostfixTail(
	base Expr,
	children []antlr.Tree,
	start int,
) Expr {
	cur := base
	for i := start; i < len(children); {
		tn, ok := children[i].(antlr.TerminalNode)
		if !ok {
			i++
			continue
		}
		tok := tn.GetSymbol()
		if tok == nil {
			i++
			continue
		}
		tt := dmlex.GetTokenType(tok)
		if cur == nil {
			cur = &badExpr{nodeSpan: InvalidSpan}
		}
		switch tt {
		case dmlex.TokenDot, dmlex.TokenArrow:
			var ea dmlex.IExpressionAccessIdentContext
			endSpan := b.tokSpan(tok)
			if i+1 < len(children) {
				if next, ok := children[i+1].(dmlex.IExpressionAccessIdentContext); ok {
					ea = next
					endSpan = b.ruleSpan(next)
					i++
				}
			}
			cur = b.buildMemberExpr(
				cur,
				tt == dmlex.TokenArrow,
				ea,
				spanMerge(cur.Span(), endSpan),
			)
			i++
		case dmlex.TokenLbrack:
			var idxExpr Expr
			var bs dmlex.IBitSliceContext
			endSpan := b.tokSpan(tok)
			j := i + 1
			for j < len(children) {
				switch ch := children[j].(type) {
				case dmlex.IExpressionContext:
					idxExpr = b.buildExpression(ch)
				case dmlex.IBitSliceContext:
					bs = ch
				case antlr.TerminalNode:
					if dmlex.GetTokenType(ch.GetSymbol()) == dmlex.TokenRbrack {
						endSpan = b.tokSpan(ch.GetSymbol())
						j++
						goto doneBrack
					}
				}
				j++
			}
		doneBrack:
			fullSpan := spanMerge(cur.Span(), endSpan)
			if bs != nil {
				var lsb Expr
				if bs.Expression() != nil {
					lsb = b.buildExpression(bs.Expression())
				}
				var endian Ident
				if bs.Endianflag() != nil && bs.Endianflag().Ident() != nil {
					endian = b.buildIdent(bs.Endianflag().Ident())
				}
				cur = &bitSliceExpr{
					x:        cur,
					msb:      idxExpr,
					lsb:      lsb,
					endian:   endian,
					nodeSpan: fullSpan,
				}
			} else {
				cur = &indexExpr{
					x:        cur,
					index:    idxExpr,
					nodeSpan: fullSpan,
				}
			}
			i = j
		case dmlex.TokenLparen:
			var args []Expr
			endSpan := b.tokSpan(tok)
			j := i + 1
			for j < len(children) {
				switch ch := children[j].(type) {
				case dmlex.ISingleInitializerArrayContext:
					args = b.buildSingleInitializerArray(ch)
				case antlr.TerminalNode:
					if dmlex.GetTokenType(ch.GetSymbol()) == dmlex.TokenRparen {
						endSpan = b.tokSpan(ch.GetSymbol())
						j++
						goto doneParen
					}
				}
				j++
			}
		doneParen:
			cur = &callExpr{
				fun:      cur,
				args:     args,
				nodeSpan: spanMerge(cur.Span(), endSpan),
			}
			i = j
		case dmlex.TokenInc, dmlex.TokenDec:
			cur = &unaryExpr{
				op:        mapTokenKind(tt),
				x:         cur,
				isPostfix: true,
				nodeSpan:  spanMerge(cur.Span(), b.tokSpan(tok)),
			}
			i++
		default:
			i++
		}
	}
	return cur
}

func (b *builder) buildMemberExpr(
	x Expr,
	arrow bool,
	ea dmlex.IExpressionAccessIdentContext,
	sp Span,
) Expr {
	m := &memberExpr{
		x:            x,
		arrow:        arrow,
		memberTokIdx: -1,
		nodeSpan:     sp,
	}
	if ea == nil {
		return m
	}
	switch {
	case ea.THIS() != nil:
		m.memberKeyword = TokenThis
		m.memberTokIdx = b.mapTokIdx(ea.THIS().GetSymbol())
	case ea.DEFAULT() != nil:
		m.memberKeyword = TokenDefault
		m.memberTokIdx = b.mapTokIdx(ea.DEFAULT().GetSymbol())
	case ea.TEMPLATE() != nil:
		m.memberKeyword = TokenTemplate
		m.memberTokIdx = b.mapTokIdx(ea.TEMPLATE().GetSymbol())
	case ea.Objident() != nil:
		m.member = b.buildObjident(ea.Objident())
		if m.member != nil {
			m.memberTokIdx = m.member.TokIdx()
		}
	}
	return m
}

func (b *builder) buildPrimaryExpr(ctx dmlex.IPrimaryExprContext) Expr {
	if ctx == nil {
		return nil
	}
	switch p := ctx.(type) {
	case *dmlex.CastExprContext:
		return &castExpr{
			x:        b.buildExpression(p.Expression()),
			typ:      b.buildCtypedecl(p.Ctypedecl()),
			nodeSpan: b.ruleSpan(p),
		}
	case *dmlex.StringifyExprContext:
		return &stringifyExpr{
			x:        b.buildExpression(p.Expression()),
			nodeSpan: b.ruleSpan(p),
		}
	case *dmlex.EachExprContext:
		return &eachExpr{
			template: b.buildObjident(p.Objident()),
			in:       b.buildExpression(p.Expression()),
			nodeSpan: b.ruleSpan(p),
		}
	case *dmlex.SizeoftypeParenExprContext:
		return &sizeofTypeExpr{
			typ:      b.buildCtypedecl(p.Ctypedecl()),
			paren:    true,
			nodeSpan: b.ruleSpan(p),
		}
	case *dmlex.ParenExprContext:
		return &parenExpr{
			x:        b.buildExpression(p.Expression()),
			nodeSpan: b.ruleSpan(p),
		}
	case *dmlex.ArrayLiteralExprContext:
		var elems []Expr
		if p.Expression_list() != nil &&
			p.Expression_list().Expression_list_ntc_nonempty() != nil {
			elems = b.buildExpressionListNtc(
				p.Expression_list().Expression_list_ntc_nonempty(),
			)
		}
		return &arrayLit{
			elems:    elems,
			nodeSpan: b.ruleSpan(p),
		}
	case *dmlex.LiteralAtomContext:
		if p.ExpressionIdent() == nil {
			return &badExpr{nodeSpan: b.ruleSpan(p)}
		}
		return b.buildExpressionIdent(p.ExpressionIdent())
	default:
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	}
}

func (b *builder) buildExpressionIdent(
	ctx dmlex.IExpressionIdentContext,
) Expr {
	if ctx == nil {
		return nil
	}
	switch {
	case ctx.NumericLiteral() != nil:
		tok := ctx.NumericLiteral().GetStart()
		if tok == nil {
			return &badExpr{nodeSpan: b.ruleSpan(ctx)}
		}
		return &basicLit{
			kind:     mapTokenKind(dmlex.GetTokenType(tok)),
			value:    ctx.NumericLiteral().GetText(),
			tokIdx:   b.mapTokIdx(tok),
			nodeSpan: b.ruleSpan(ctx),
		}
	case ctx.StringLiteral() != nil:
		tok := ctx.StringLiteral().GetStart()
		return &basicLit{
			kind:     TokenStringLiteral,
			value:    ctx.StringLiteral().GetText(),
			tokIdx:   b.mapTokIdx(tok),
			nodeSpan: b.ruleSpan(ctx),
		}
	case ctx.UNDEFINED() != nil:
		tok := ctx.UNDEFINED().GetSymbol()
		return &keywordExpr{
			kind:     TokenUndefined,
			tokIdx:   b.mapTokIdx(tok),
			nodeSpan: b.tokSpan(tok),
		}
	case ctx.ExpressionAccessIdent() != nil:
		ea := ctx.ExpressionAccessIdent()
		switch {
		case ea.THIS() != nil:
			tok := ea.THIS().GetSymbol()
			return &keywordExpr{
				kind:     TokenThis,
				tokIdx:   b.mapTokIdx(tok),
				nodeSpan: b.tokSpan(tok),
			}
		case ea.DEFAULT() != nil:
			tok := ea.DEFAULT().GetSymbol()
			return &keywordExpr{
				kind:     TokenDefault,
				tokIdx:   b.mapTokIdx(tok),
				nodeSpan: b.tokSpan(tok),
			}
		case ea.TEMPLATE() != nil:
			tok := ea.TEMPLATE().GetSymbol()
			return &keywordExpr{
				kind:     TokenTemplate,
				tokIdx:   b.mapTokIdx(tok),
				nodeSpan: b.tokSpan(tok),
			}
		case ea.Objident() != nil:
			if id := b.buildObjident(ea.Objident()); id != nil {
				return id
			}
		}
	}
	return &badExpr{nodeSpan: b.ruleSpan(ctx)}
}

func (b *builder) buildExpressionListNtc(
	ctx dmlex.IExpression_list_ntc_nonemptyContext,
) []Expr {
	if ctx == nil {
		return nil
	}
	raw := ctx.AllExpression()
	out := make([]Expr, 0, len(raw))
	for _, e := range raw {
		if expr := b.buildExpression(e); expr != nil {
			out = append(out, expr)
		}
	}
	return out
}

func (b *builder) buildComposedStringLiteral(
	ctx dmlex.IComposed_string_literalContext,
) Expr {
	if ctx == nil || b.mode != ParseFull {
		return nil
	}
	sconsts := ctx.AllUtf8_sconst()
	if len(sconsts) == 0 {
		return &badExpr{nodeSpan: b.ruleSpan(ctx)}
	}
	buildAtom := func(sc dmlex.IUtf8_sconstContext) Expr {
		if sc == nil || sc.STRING_LITERAL() == nil {
			return &badExpr{nodeSpan: b.ruleSpan(sc)}
		}
		tok := sc.STRING_LITERAL().GetSymbol()
		if tok == nil {
			return &badExpr{nodeSpan: b.ruleSpan(sc)}
		}
		return &basicLit{
			kind:     TokenStringLiteral,
			value:    tok.GetText(),
			tokIdx:   b.mapTokIdx(tok),
			nodeSpan: b.tokSpan(tok),
		}
	}
	acc := buildAtom(sconsts[0])
	for _, sc := range sconsts[1:] {
		rhs := buildAtom(sc)
		acc = &binaryExpr{
			left:     acc,
			op:       TokenAdd,
			right:    rhs,
			nodeSpan: spanMerge(acc.Span(), rhs.Span()),
		}
	}
	return acc
}

func (b *builder) buildBracketedStringLiteral(
	ctx dmlex.IBracketed_string_literalContext,
) Expr {
	if ctx == nil || b.mode != ParseFull {
		return nil
	}
	inner := b.buildComposedStringLiteral(ctx.Composed_string_literal())
	if ctx.LPAREN() != nil {
		return &parenExpr{
			x:        inner,
			nodeSpan: b.ruleSpan(ctx),
		}
	}
	return inner
}

func (b *builder) buildInitializer(ctx dmlex.IInitializerContext) Expr {
	if ctx == nil || b.mode != ParseFull {
		return nil
	}
	if ctx.SingleInitializer() != nil {
		return b.buildSingleInitializer(ctx.SingleInitializer())
	}
	if ctx.ArgumentsList() != nil {
		return b.buildArgumentsList(ctx.ArgumentsList())
	}
	return &badExpr{nodeSpan: b.ruleSpan(ctx)}
}

func (b *builder) buildSingleInitializer(
	ctx dmlex.ISingleInitializerContext,
) Expr {
	if ctx == nil {
		return nil
	}
	if ctx.Expression() != nil {
		return b.buildExpression(ctx.Expression())
	}
	if ctx.CdeclInitializer() != nil {
		return b.buildCdeclInitializer(ctx.CdeclInitializer())
	}
	return &badExpr{nodeSpan: b.ruleSpan(ctx)}
}

func (b *builder) buildSingleInitializerArray(
	ctx dmlex.ISingleInitializerArrayContext,
) []Expr {
	if ctx == nil {
		return nil
	}
	raw := ctx.AllSingleInitializer()
	out := make([]Expr, 0, len(raw))
	for _, si := range raw {
		if expr := b.buildSingleInitializer(si); expr != nil {
			out = append(out, expr)
		}
	}
	return out
}

func (b *builder) buildArgumentsList(
	ctx dmlex.IArgumentsListContext,
) Expr {
	if ctx == nil {
		return nil
	}
	var elems []Expr
	if ctx.SingleInitializer() != nil {
		if first := b.buildSingleInitializer(
			ctx.SingleInitializer(),
		); first != nil {
			elems = append(elems, first)
		}
	}
	if ctx.SingleInitializerArray() != nil {
		elems = append(
			elems,
			b.buildSingleInitializerArray(ctx.SingleInitializerArray())...,
		)
	}
	return &tupleLit{
		elems:    elems,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildCdeclInitializer(
	ctx dmlex.ICdeclInitializerContext,
) Expr {
	if ctx == nil {
		return nil
	}
	var elems []Expr
	hasEllipsis := false
	if ctx.SingleInitializerArray() != nil {
		elems = b.buildSingleInitializerArray(ctx.SingleInitializerArray())
	} else if dlist := ctx.Designated_struct_initializer_list(); dlist != nil {
		hasEllipsis = dlist.ELLIPSIS() != nil
		for _, ds := range dlist.AllDesignatedStructInitializer() {
			if ds == nil {
				continue
			}
			elems = append(elems, &designatedInit{
				field:    b.buildIdent(ds.Ident()),
				value:    b.buildSingleInitializer(ds.SingleInitializer()),
				nodeSpan: b.ruleSpan(ds),
			})
		}
	}
	return &compoundLit{
		elems:       elems,
		hasEllipsis: hasEllipsis,
		nodeSpan:    b.ruleSpan(ctx),
	}
}
