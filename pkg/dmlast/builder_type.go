// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"github.com/antlr4-go/antlr/v4"
	"github.com/timoschenko/dmltools/pkg/dmlex"
)

func (b *builder) buildCvarDecls(cvar dmlex.ICvarDeclContext) []FieldVar {
	if cvar == nil {
		return nil
	}
	var cdecls []dmlex.ICdeclContext
	if cvar.Cdecl() != nil {
		cdecls = append(cdecls, cvar.Cdecl())
	}
	if cvar.Cdecl_list() != nil {
		cdecls = append(cdecls, cvar.Cdecl_list().AllCdecl()...)
	}
	out := make([]FieldVar, 0, len(cdecls))
	for _, cd := range cdecls {
		if fv := b.buildCdecl(cd); fv != nil {
			out = append(out, fv)
		}
	}
	return out
}

func (b *builder) buildCdeclList(list dmlex.ICdecl_listContext) []FieldVar {
	if list == nil {
		return nil
	}
	raw := list.AllCdecl()
	out := make([]FieldVar, 0, len(raw))
	for _, cd := range raw {
		if fv := b.buildCdecl(cd); fv != nil {
			out = append(out, fv)
		}
	}
	return out
}

func (b *builder) buildCdecl(cd dmlex.ICdeclContext) *fieldVar {
	if cd == nil {
		return nil
	}
	sp := b.ruleSpan(cd)
	baseType, implicitIdent := b.buildBasetypeWithImplicitIdent(
		cd.Basetype(),
		cd.Cdecl_qualifier_ident_array_func(),
	)
	if baseType == nil {
		baseType = &badType{nodeSpan: sp}
	}
	if cd.CONST() != nil {
		baseType = &qualifiedType{
			isConst:  true,
			elem:     baseType,
			nodeSpan: sp,
		}
	}

	name, finalType, isConst, isFunc := b.applyQIAF(
		baseType,
		cd.CONST() != nil,
		cd.Cdecl_qualifier_ident_array_func(),
	)
	if name == nil && implicitIdent != nil {
		name = implicitIdent
	}

	return &fieldVar{
		name:     name,
		typ:      finalType,
		isConst:  isConst,
		isFunc:   isFunc,
		nodeSpan: sp,
	}
}

func (b *builder) buildCtypedecl(ct dmlex.ICtypedeclContext) TypeExpr {
	if ct == nil {
		return nil
	}
	sp := b.ruleSpan(ct)
	baseType, _ := b.buildBasetypeWithImplicitIdent(ct.Basetype(), nil)
	if baseType == nil {
		baseType = &badType{nodeSpan: sp}
	}
	if ct.CONST() != nil {
		baseType = &qualifiedType{
			isConst:  true,
			elem:     baseType,
			nodeSpan: sp,
		}
	}
	return b.applyCtypedeclPtr(baseType, ct.Ctypedecl_ptr())
}

func (b *builder) applyCtypedeclPtr(
	base TypeExpr,
	ptr dmlex.ICtypedecl_ptrContext,
) TypeExpr {
	if ptr == nil {
		return base
	}
	cur := base
	for _, child := range ptr.GetChildren() {
		switch node := child.(type) {
		case antlr.TerminalNode:
			switch dmlex.GetTokenType(node.GetSymbol()) {
			case dmlex.TokenMul:
				cur = &pointerType{
					elem:     cur,
					nodeSpan: b.tokSpan(node.GetSymbol()),
				}
			case dmlex.TokenConst:
				cur = &qualifiedType{
					isConst:  true,
					elem:     cur,
					nodeSpan: b.tokSpan(node.GetSymbol()),
				}
			}
		case dmlex.ICtypedecl_simpleContext:
			if node.Ctypedecl_ptr() != nil {
				cur = b.applyCtypedeclPtr(cur, node.Ctypedecl_ptr())
			}
		}
	}
	return cur
}

func (b *builder) buildBasetypeWithImplicitIdent(
	bt dmlex.IBasetypeContext,
	q dmlex.ICdecl_qualifier_ident_array_funcContext,
) (TypeExpr, Ident) {
	if bt == nil {
		return nil, nil
	}
	sp := b.ruleSpan(bt)
	switch {
	case bt.SEQUENCE() != nil:
		var tmpl Ident
		if su := bt.Signed_or_unsigned_typeident(); su != nil &&
			su.Typeident() != nil {
			tmpl = b.identFromRule(su.Typeident())
		}
		return &sequenceType{template: tmpl, nodeSpan: sp}, nil
	case bt.HOOK() != nil:
		var params []FieldVar
		if bt.Cdecl_list() != nil {
			params = b.buildCdeclList(bt.Cdecl_list())
		}
		return &hookType{params: params, nodeSpan: sp}, nil
	case bt.Signed_or_unsigned_typeident() != nil:
		hasDeclIdent := q != nil && b.hasIdentInQIAF(q)
		return b.buildSignedOrUnsignedType(
			bt.Signed_or_unsigned_typeident(),
			!hasDeclIdent,
		)
	case bt.Struct_() != nil:
		return b.buildStructType(bt.Struct_()), nil
	case bt.Union() != nil:
		return b.buildUnionType(bt.Union()), nil
	case bt.Layout() != nil:
		return b.buildLayoutType(bt.Layout()), nil
	case bt.Bitfields() != nil:
		return b.buildBitfieldsType(bt.Bitfields()), nil
	case bt.Typeof() != nil:
		return b.buildTypeofType(bt.Typeof()), nil
	default:
		return &badType{nodeSpan: sp}, nil
	}
}

func (b *builder) buildSignedOrUnsignedType(
	su dmlex.ISigned_or_unsigned_typeidentContext,
	allowImplicitVar bool,
) (TypeExpr, Ident) {
	if su == nil {
		return nil, nil
	}
	sp := b.ruleSpan(su)
	var sign string
	signSpan := InvalidSpan
	signTokIdx := -1

	if su.UNSIGNED() != nil {
		sign = "unsigned"
		signSpan = b.tokSpan(su.UNSIGNED().GetSymbol())
		signTokIdx = b.mapTokIdx(su.UNSIGNED().GetSymbol())
	} else if su.SIGNED() != nil {
		sign = "signed"
		signSpan = b.tokSpan(su.SIGNED().GetSymbol())
		signTokIdx = b.mapTokIdx(su.SIGNED().GetSymbol())
	}

	ti := su.Typeident()
	if ti == nil {
		return &namedType{
			sign:       sign,
			signSpan:   signSpan,
			signTokIdx: signTokIdx,
			isBuiltin:  sign != "",
			nodeSpan:   sp,
		}, nil
	}

	// DML allows `unsigned x;` where ANTLR parses `x` as `typeident -> ident`.
	if allowImplicitVar && sign != "" && ti.Ident() != nil {
		implicitName := b.buildIdent(ti.Ident())
		return &namedType{
			sign:       sign,
			signSpan:   signSpan,
			signTokIdx: signTokIdx,
			isBuiltin:  true,
			nodeSpan:   signSpan,
		}, implicitName
	}

	nameIdent := b.identFromRule(ti)
	isBuiltin := false
	if ti.Ident() == nil && ti.REGISTER() == nil {
		isBuiltin = true
	} else if nameIdent != nil && IsBuiltinTypeName(nameIdent.Name()) {
		isBuiltin = true
	}

	return &namedType{
		sign:       sign,
		signSpan:   signSpan,
		signTokIdx: signTokIdx,
		name:       nameIdent,
		isBuiltin:  isBuiltin,
		nodeSpan:   sp,
	}, nil
}

func (b *builder) buildStructType(st dmlex.IStructContext) TypeExpr {
	if st == nil {
		return nil
	}
	var tag Ident
	if st.Ident() != nil {
		tag = b.buildIdent(st.Ident())
	}
	var fields []FieldVar
	for _, sd := range st.AllStructDecls() {
		if sd == nil || sd.Cdecl() == nil {
			continue
		}
		fv := b.buildCdecl(sd.Cdecl())
		if fv == nil {
			continue
		}
		fv.nodeSpan = b.ruleSpan(sd)
		if sd.Expression() != nil {
			fv.bitWidth = b.buildExprOrNil(sd.Expression())
		}
		fields = append(fields, fv)
	}
	return &structType{
		tag:      tag,
		hasBody:  st.LBRACE() != nil,
		fields:   fields,
		nodeSpan: b.ruleSpan(st),
	}
}

func (b *builder) buildUnionType(un dmlex.IUnionContext) TypeExpr {
	if un == nil {
		return nil
	}
	var tag Ident
	if un.Ident() != nil {
		tag = b.buildIdent(un.Ident())
	}
	var fields []FieldVar
	for _, sd := range un.AllStructDecls() {
		if sd == nil || sd.Cdecl() == nil {
			continue
		}
		fv := b.buildCdecl(sd.Cdecl())
		if fv == nil {
			continue
		}
		fv.nodeSpan = b.ruleSpan(sd)
		if sd.Expression() != nil {
			fv.bitWidth = b.buildExprOrNil(sd.Expression())
		}
		fields = append(fields, fv)
	}
	return &unionType{
		tag:      tag,
		hasBody:  un.LBRACE() != nil,
		fields:   fields,
		nodeSpan: b.ruleSpan(un),
	}
}

func (b *builder) buildLayoutType(lay dmlex.ILayoutContext) TypeExpr {
	if lay == nil {
		return nil
	}
	var endian Expr
	if lay.STRING_LITERAL() != nil {
		if tok := lay.STRING_LITERAL().GetSymbol(); tok != nil {
			endian = &basicLit{
				kind:     TokenStringLiteral,
				value:    tok.GetText(),
				tokIdx:   b.mapTokIdx(tok),
				nodeSpan: b.tokSpan(tok),
			}
		}
	}
	var fields []FieldVar
	for _, ld := range lay.AllLayoutDecls() {
		if ld == nil || ld.Cdecl() == nil {
			continue
		}
		fv := b.buildCdecl(ld.Cdecl())
		if fv == nil {
			continue
		}
		fv.nodeSpan = b.ruleSpan(ld)
		fields = append(fields, fv)
	}
	return &layoutType{
		endian:   endian,
		fields:   fields,
		nodeSpan: b.ruleSpan(lay),
	}
}

func (b *builder) buildBitfieldsType(
	bf dmlex.IBitfieldsContext,
) TypeExpr {
	if bf == nil {
		return nil
	}
	var width Expr
	if bf.INTEGER_LITERAL() != nil {
		if tok := bf.INTEGER_LITERAL().GetSymbol(); tok != nil {
			width = &basicLit{
				kind:     TokenIntegerLiteral,
				value:    tok.GetText(),
				tokIdx:   b.mapTokIdx(tok),
				nodeSpan: b.tokSpan(tok),
			}
		}
	}
	var fields []FieldVar
	for _, bd := range bf.AllBitfields_decls() {
		if bd == nil || bd.Cdecl() == nil {
			continue
		}
		fv := b.buildCdecl(bd.Cdecl())
		if fv == nil {
			continue
		}
		fv.nodeSpan = b.ruleSpan(bd)
		if bd.BitrangeDecl() != nil {
			fv.bitrange = b.buildBitrange(bd.BitrangeDecl())
		}
		fields = append(fields, fv)
	}
	return &bitfieldsType{
		width:    width,
		fields:   fields,
		nodeSpan: b.ruleSpan(bf),
	}
}

func (b *builder) buildTypeofType(to dmlex.ITypeofContext) TypeExpr {
	if to == nil {
		return nil
	}
	return &typeofType{
		expr:     b.buildTypeofExpr(to.TypeofExpr()),
		nodeSpan: b.ruleSpan(to),
	}
}

func (b *builder) hasIdentInQIAF(
	q dmlex.ICdecl_qualifier_ident_array_funcContext,
) bool {
	return q != nil && b.findIdentInIAF(q.Cdecl_ident_array_func()) != nil
}

func (b *builder) findIdentInIAF(
	iaf dmlex.ICdecl_ident_array_funcContext,
) Ident {
	switch node := iaf.(type) {
	case *dmlex.CdeclIdentContext:
		return b.buildIdent(node.Ident())
	case *dmlex.CdeclArrayContext:
		return b.findIdentInIAF(node.Cdecl_ident_array_func())
	case *dmlex.CdeclFuncArgsContext:
		return b.findIdentInIAF(node.Cdecl_ident_array_func())
	case *dmlex.CdeclFuncIdentContext:
		if node.Cdecl_qualifier_ident_array_func() != nil {
			return b.findIdentInIAF(
				node.Cdecl_qualifier_ident_array_func().
					Cdecl_ident_array_func(),
			)
		}
	}
	return nil
}

func (b *builder) applyQIAF(
	base TypeExpr,
	baseConst bool,
	q dmlex.ICdecl_qualifier_ident_array_funcContext,
) (name Ident, typ TypeExpr, isConst bool, isFunc bool) {
	if q == nil {
		return nil, base, baseConst, false
	}

	cur := base
	seenMul := false
	constAfterLastMul := false

	for _, tq := range q.AllTypeQualifier() {
		if tq == nil {
			continue
		}
		switch {
		case tq.CONST() != nil:
			constAfterLastMul = true
			cur = &qualifiedType{
				isConst:  true,
				elem:     cur,
				nodeSpan: b.ruleSpan(tq),
			}
		case tq.MUL() != nil:
			seenMul = true
			constAfterLastMul = false
			cur = &pointerType{
				elem:     cur,
				nodeSpan: b.ruleSpan(tq),
			}
		case tq.VECT() != nil:
			cur = &vectType{
				elem:     cur,
				nodeSpan: b.ruleSpan(tq),
			}
		}
	}

	if seenMul {
		isConst = constAfterLastMul
	} else {
		isConst = baseConst || constAfterLastMul
	}

	iaf := q.Cdecl_ident_array_func()
	if fnCtx, ok := iaf.(*dmlex.CdeclFuncArgsContext); ok {
		inner := fnCtx.Cdecl_ident_array_func()
		if _, isDirect := inner.(*dmlex.CdeclIdentContext); isDirect {
			isFunc = true
		} else if _, isNone := inner.(*dmlex.CdeclNoneContext); isNone {
			isFunc = true
		}
	}

	name, cur = b.applyIAF(cur, iaf)
	return name, cur, isConst, isFunc
}

func (b *builder) applyIAF(
	elem TypeExpr,
	iaf dmlex.ICdecl_ident_array_funcContext,
) (Ident, TypeExpr) {
	if iaf == nil {
		return nil, elem
	}
	switch node := iaf.(type) {
	case *dmlex.CdeclIdentContext:
		return b.buildIdent(node.Ident()), elem
	case *dmlex.CdeclNoneContext:
		return nil, elem
	case *dmlex.CdeclArrayContext:
		var lenExpr Expr
		var lenText string
		if node.Expression() != nil {
			lenText = node.Expression().GetText()
			lenExpr = b.buildExprOrNil(node.Expression())
		}
		wrapped := &arrayType{
			elem:     elem,
			length:   lenExpr,
			lenText:  lenText,
			nodeSpan: b.ruleSpan(node),
		}
		return b.applyIAF(wrapped, node.Cdecl_ident_array_func())
	case *dmlex.CdeclFuncArgsContext:
		var params []FieldVar
		var variadic bool
		if v := node.Cdecl_list_variadic(); v != nil {
			if v.ELLIPSIS() != nil {
				variadic = true
			}
			if v.Cdecl_list() != nil {
				params = b.buildCdeclList(v.Cdecl_list())
			}
		}
		wrapped := &funcType{
			elem:     elem,
			params:   params,
			variadic: variadic,
			nodeSpan: b.ruleSpan(node),
		}
		return b.applyIAF(wrapped, node.Cdecl_ident_array_func())
	case *dmlex.CdeclFuncIdentContext:
		name, innerType, _, _ := b.applyQIAF(
			elem,
			false,
			node.Cdecl_qualifier_ident_array_func(),
		)
		return name, innerType
	default:
		return nil, elem
	}
}
