// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"github.com/timoschenko/dmltools/pkg/dmlex"
)

func (b *builder) buildVersionDecl(ctx dmlex.IDmlTagContext) VersionDecl {
	if ctx == nil {
		return nil
	}
	var ver string
	verSpan := InvalidSpan
	verTokIdx := -1
	if fl := ctx.FLOAT_LITERAL(); fl != nil {
		if tok := fl.GetSymbol(); tok != nil {
			ver = tok.GetText()
			verSpan = b.tokSpan(tok)
			verTokIdx = b.mapTokIdx(tok)
		}
	}
	return &versionDecl{
		version:       ver,
		versionSpan:   verSpan,
		versionTokIdx: verTokIdx,
		nodeSpan:      b.ruleSpan(ctx),
	}
}

func (b *builder) buildProvisionalDecl(
	ctx dmlex.IProvisionalTagContext,
) ProvisionalDecl {
	if ctx == nil {
		return nil
	}
	return &provisionalDecl{
		features: b.buildIdentList(ctx.IdentList()),
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildDeviceDecl(ctx dmlex.IDeviceTagContext) DeviceDecl {
	if ctx == nil {
		return nil
	}
	kwSpan := InvalidSpan
	kwTokIdx := -1
	if dev := ctx.DEVICE(); dev != nil {
		kwSpan = b.tokSpan(dev.GetSymbol())
		kwTokIdx = b.mapTokIdx(dev.GetSymbol())
	}
	return &deviceDecl{
		doc:           b.extractDocComment(ctx),
		name:          b.buildObjident(ctx.Objident()),
		keywordSpan:   kwSpan,
		keywordTokIdx: kwTokIdx,
		nodeSpan:      b.ruleSpan(ctx),
	}
}

func (b *builder) buildBitorderDecl(
	ctx dmlex.IBitorderTagContext,
) BitorderDecl {
	if ctx == nil {
		return nil
	}
	var endian string
	endianSpan := InvalidSpan
	endianTokIdx := -1
	if en := ctx.ENDIAN(); en != nil {
		if tok := en.GetSymbol(); tok != nil {
			endian = tok.GetText()
			endianSpan = b.tokSpan(tok)
			endianTokIdx = b.mapTokIdx(tok)
		}
	}
	return &bitorderDecl{
		endian:       endian,
		endianSpan:   endianSpan,
		endianTokIdx: endianTokIdx,
		nodeSpan:     b.ruleSpan(ctx),
	}
}

func (b *builder) buildDeviceStatements(
	stmts dmlex.IDeviceStatementsContext,
) []Decl {
	if stmts == nil {
		return nil
	}
	raw := stmts.AllDeviceStatement()
	out := make([]Decl, 0, len(raw))
	for _, s := range raw {
		if d := b.buildDeviceStatement(s); d != nil {
			out = append(out, d)
		}
	}
	return out
}

func (b *builder) buildDeviceStatement(
	stmt dmlex.IDeviceStatementContext,
) Decl {
	if stmt == nil {
		return nil
	}
	if b.mode == ParseImportsOnly {
		switch {
		case stmt.ImportStatement() != nil:
			return b.buildImportDecl(stmt.ImportStatement())
		case stmt.ToplevelIf() != nil:
			return b.buildToplevelIf(stmt.ToplevelIf())
		default:
			return nil
		}
	}

	sp := b.ruleSpan(stmt)
	switch {
	case stmt.TemplateStatement() != nil:
		return b.buildTemplateDecl(stmt.TemplateStatement())
	case stmt.Object() != nil:
		return b.buildObject(stmt.Object())
	case stmt.Param() != nil:
		return b.buildParamDecl(stmt.Param())
	case stmt.MethodUnified() != nil:
		return b.buildMethodDecl(stmt.MethodUnified())
	case stmt.ConstantStatement() != nil:
		return b.buildConstantDecl(stmt.ConstantStatement())
	case stmt.LogGroupStatement() != nil:
		return b.buildLogGroupDecl(stmt.LogGroupStatement())
	case stmt.TypedefStatement() != nil:
		return b.buildTypedefDecl(stmt.TypedefStatement())
	case stmt.ExternStatement() != nil:
		return b.buildExternDecl(stmt.ExternStatement())
	case stmt.ImportStatement() != nil:
		return b.buildImportDecl(stmt.ImportStatement())
	case stmt.ExportStatement() != nil:
		return b.buildExportDecl(stmt.ExportStatement())
	case stmt.IneachStatement() != nil:
		return b.buildInEachDecl(stmt.IneachStatement())
	case stmt.ToplevelIf() != nil:
		return b.buildToplevelIf(stmt.ToplevelIf())
	case stmt.IstemplateStatement() != nil:
		return b.buildIsTemplateDecl(stmt.IstemplateStatement())
	case stmt.CCodeBlock() != nil:
		return b.buildCCodeDecl(stmt.CCodeBlock())
	case stmt.ErrorStatement() != nil:
		return b.buildErrorDecl(stmt.ErrorStatement())
	default:
		return &badDecl{nodeSpan: sp}
	}
}

func (b *builder) buildImportDecl(
	ctx dmlex.IImportStatementContext,
) Decl {
	if ctx == nil {
		return nil
	}
	var raw, clean string
	pathSpan := InvalidSpan
	if lit := ctx.STRING_LITERAL(); lit != nil {
		if tok := lit.GetSymbol(); tok != nil {
			raw = tok.GetText()
			clean = dmlex.UnquoteDmlString(raw)
			pathSpan = b.tokSpan(tok)
		}
	}
	return &importDecl{
		doc:      b.extractDocComment(ctx),
		path:     clean,
		rawPath:  raw,
		pathSpan: pathSpan,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildToplevelIf(ctx dmlex.IToplevelIfContext) IfDecl {
	if ctx == nil {
		return nil
	}
	var decls []Decl
	if tis := ctx.ToplevelIfStatement(); tis != nil &&
		tis.DeviceStatements() != nil {
		decls = b.buildDeviceStatements(tis.DeviceStatements())
	}
	var elseIf IfDecl
	var elseDecls []Decl
	if tes := ctx.ToplevelElseStatement(); tes != nil {
		if tes.DeviceStatements() != nil {
			elseDecls = b.buildDeviceStatements(tes.DeviceStatements())
		} else if tes.ToplevelIf() != nil {
			elseIf = b.buildToplevelIf(tes.ToplevelIf())
		}
	}
	return &ifDecl{
		doc:      b.extractDocComment(ctx),
		cond:     b.buildCondExpr(ctx.ConditionExpression()),
		thenDecl: decls,
		elseIf:   elseIf,
		elseDecl: elseDecls,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildTemplateDecl(
	ctx dmlex.ITemplateStatementContext,
) Decl {
	if ctx == nil {
		return nil
	}
	var tmpls []Ident
	if ctx.IstemplateExpr() != nil &&
		ctx.IstemplateExpr().IstemplateList() != nil {
		tmpls = b.buildObjidentList(
			ctx.IstemplateExpr().IstemplateList().AllObjident(),
		)
	}
	bodies := ctx.AllTemplateBody()
	decls := make([]Decl, 0, len(bodies))
	for _, tb := range bodies {
		if tb == nil {
			continue
		}
		switch {
		case tb.ObjectStatement() != nil:
			if d := b.buildObjectStatement(tb.ObjectStatement()); d != nil {
				decls = append(decls, d)
			}
		case tb.Hook_decl() != nil:
			if hd := b.buildHookDecl(
				tb.Hook_decl(),
				tb.SHARED() != nil,
			); hd != nil {
				if tb.SHARED() != nil {
					hd.nodeSpan = b.ruleSpan(tb)
					if hd.doc == nil {
						hd.doc = b.extractDocComment(tb)
					}
				}
				decls = append(decls, hd)
			}
		}
	}
	return &templateDecl{
		doc:       b.extractDocComment(ctx),
		name:      b.buildObjident(ctx.Objident()),
		templates: tmpls,
		decls:     decls,
		nodeSpan:  b.ruleSpan(ctx),
	}
}

func (b *builder) buildObject(obj dmlex.IObjectContext) Decl {
	if obj == nil {
		return nil
	}
	switch {
	case obj.Object_decl() != nil:
		return b.buildObjectDecl(obj.Object_decl(), obj)
	case obj.SessionOrSavedStatement() != nil:
		if vd := b.buildSessionOrSaved(
			obj.SessionOrSavedStatement(),
			obj,
		); vd != nil {
			return vd
		}
		return nil
	case obj.Hook_decl() != nil:
		if hd := b.buildHookDecl(obj.Hook_decl(), false); hd != nil {
			return hd
		}
		return nil
	default:
		return &badDecl{nodeSpan: b.ruleSpan(obj)}
	}
}

func (b *builder) buildObjectDecl(
	ctx dmlex.IObject_declContext,
	parentObj dmlex.IObjectContext,
) Decl {
	if ctx == nil {
		return nil
	}
	kind := ObjectUnknown
	switch {
	case ctx.REGISTER() != nil:
		kind = ObjectRegister
	case ctx.FIELD() != nil:
		kind = ObjectField
	case ctx.Object_type() != nil:
		ot := ctx.Object_type()
		switch {
		case ot.BANK() != nil:
			kind = ObjectBank
		case ot.GROUP() != nil:
			kind = ObjectGroup
		case ot.PORT() != nil:
			kind = ObjectPort
		case ot.ATTRIBUTE() != nil:
			kind = ObjectAttribute
		case ot.CONNECT() != nil:
			kind = ObjectConnect
		case ot.EVENT() != nil:
			kind = ObjectEvent
		case ot.IMPLEMENT() != nil:
			kind = ObjectImplement
		case ot.INTERFACE() != nil:
			kind = ObjectInterface
		case ot.SUBDEVICE() != nil:
			kind = ObjectSubdevice
		}
	}

	var dims []ArrayDim
	if al := ctx.Array_list(); al != nil {
		for _, ad := range al.AllArraydef() {
			if ad == nil {
				continue
			}
			dims = append(dims, &arrayDim{
				index:      b.buildIdent(ad.Ident()),
				bound:      b.buildExprOrNil(ad.Expression()),
				isEllipsis: ad.ELLIPSIS() != nil,
				nodeSpan:   b.ruleSpan(ad),
			})
		}
	}

	var sizeExpr, offsetExpr, desc Expr
	if ctx.SizeSpec() != nil {
		sizeExpr = b.buildExprOrNil(ctx.SizeSpec().Expression())
	}
	if ctx.OffsetSpec() != nil {
		offsetExpr = b.buildExprOrNil(ctx.OffsetSpec().Expression())
	}
	var bitrange Bitrange
	if ctx.BitrangeDecl() != nil {
		bitrange = b.buildBitrange(ctx.BitrangeDecl())
	}

	var tmpls []Ident
	var decls []Decl
	hasBody := false
	if ob := ctx.ObjectBody(); ob != nil {
		if ob.IstemplateExpr() != nil &&
			ob.IstemplateExpr().IstemplateList() != nil {
			tmpls = b.buildObjidentList(
				ob.IstemplateExpr().IstemplateList().AllObjident(),
			)
		}
		if ob.ObjectDescSpec() != nil {
			desc = b.buildComposedStringLiteral(
				ob.ObjectDescSpec().Composed_string_literal(),
			)
		}
		hasBody = ob.LBRACE() != nil
		for _, os := range ob.AllObjectStatement() {
			if d := b.buildObjectStatement(os); d != nil {
				decls = append(decls, d)
			}
		}
	}

	doc := b.extractDocComment(ctx)
	if doc == nil && parentObj != nil {
		doc = b.extractDocComment(parentObj)
	}

	return &objectDecl{
		doc:       doc,
		kind:      kind,
		in:        ctx.IN() != nil,
		name:      b.buildObjident(ctx.Objident()),
		dims:      dims,
		size:      sizeExpr,
		offset:    offsetExpr,
		bitrange:  bitrange,
		templates: tmpls,
		desc:      desc,
		decls:     decls,
		hasBody:   hasBody,
		nodeSpan:  b.ruleSpan(ctx),
	}
}

func (b *builder) buildBitrange(ctx dmlex.IBitrangeDeclContext) Bitrange {
	if ctx == nil {
		return nil
	}
	var msb, lsb Expr
	if ctx.Expression(0) != nil {
		msb = b.buildExprOrNil(ctx.Expression(0))
	}
	if ctx.Expression(1) != nil {
		lsb = b.buildExprOrNil(ctx.Expression(1))
	}
	return &bitrangeNode{
		msb:      msb,
		lsb:      lsb,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildObjectStatement(
	stmt dmlex.IObjectStatementContext,
) Decl {
	if stmt == nil {
		return nil
	}
	switch {
	case stmt.Object() != nil:
		return b.buildObject(stmt.Object())
	case stmt.Param() != nil:
		return b.buildParamDecl(stmt.Param())
	case stmt.MethodUnified() != nil:
		return b.buildMethodDecl(stmt.MethodUnified())
	case stmt.IneachStatement() != nil:
		return b.buildInEachDecl(stmt.IneachStatement())
	case stmt.ObjectIf() != nil:
		return b.buildObjectIf(stmt.ObjectIf())
	case stmt.IstemplateStatement() != nil:
		return b.buildIsTemplateDecl(stmt.IstemplateStatement())
	case stmt.ErrorStatement() != nil:
		return b.buildErrorDecl(stmt.ErrorStatement())
	default:
		return &badDecl{nodeSpan: b.ruleSpan(stmt)}
	}
}

func (b *builder) buildObjectIf(ctx dmlex.IObjectIfContext) IfDecl {
	if ctx == nil {
		return nil
	}
	var decls []Decl
	if ois := ctx.ObjectIfStatement(); ois != nil {
		for _, os := range ois.AllObjectStatement() {
			if d := b.buildObjectStatement(os); d != nil {
				decls = append(decls, d)
			}
		}
	}
	var elseIf IfDecl
	var elseDecls []Decl
	if oes := ctx.ObjectElseStatement(); oes != nil {
		for _, os := range oes.AllObjectStatement() {
			if d := b.buildObjectStatement(os); d != nil {
				elseDecls = append(elseDecls, d)
			}
		}
		if oes.ObjectIf() != nil {
			elseIf = b.buildObjectIf(oes.ObjectIf())
		}
	}
	return &ifDecl{
		doc:      b.extractDocComment(ctx),
		cond:     b.buildCondExpr(ctx.ConditionExpression()),
		thenDecl: decls,
		elseIf:   elseIf,
		elseDecl: elseDecls,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildInEachDecl(
	ctx dmlex.IIneachStatementContext,
) Decl {
	if ctx == nil {
		return nil
	}
	var tmpls []Ident
	var paren bool
	tmplsSpan := InvalidSpan
	if il := ctx.IstemplateList(); il != nil {
		tmpls = b.buildObjidentList(il.AllObjident())
		paren = il.LPAREN() != nil
		tmplsSpan = b.ruleSpan(il)
	}
	raw := ctx.AllObjectStatement()
	decls := make([]Decl, 0, len(raw))
	for _, os := range raw {
		if d := b.buildObjectStatement(os); d != nil {
			decls = append(decls, d)
		}
	}
	return &inEachDecl{
		doc:           b.extractDocComment(ctx),
		templates:     tmpls,
		paren:         paren,
		templatesSpan: tmplsSpan,
		decls:         decls,
		nodeSpan:      b.ruleSpan(ctx),
	}
}

func (b *builder) buildIsTemplateDecl(
	ctx dmlex.IIstemplateStatementContext,
) Decl {
	if ctx == nil {
		return nil
	}
	var tmpls []Ident
	if ctx.IstemplateExpr() != nil &&
		ctx.IstemplateExpr().IstemplateList() != nil {
		tmpls = b.buildObjidentList(
			ctx.IstemplateExpr().IstemplateList().AllObjident(),
		)
	}
	return &isTemplateDecl{
		doc:       b.extractDocComment(ctx),
		templates: tmpls,
		nodeSpan:  b.ruleSpan(ctx),
	}
}

func (b *builder) buildMethodDecl(m dmlex.IMethodUnifiedContext) Decl {
	if m == nil {
		return nil
	}
	var (
		nameCtx   dmlex.IObjidentContext
		qualCtx   dmlex.IMethodQualifiersContext
		paramCtx  dmlex.IMethodParamsMaybeUntypedContext
		outCtx    dmlex.IMethodOutParamsContext
		throws    bool
		isDefault bool
		body      BlockStmt
	)

	switch ctx := m.(type) {
	case *dmlex.MethodUnifiedDeclarationContext:
		nameCtx = ctx.Objident()
		qualCtx = ctx.MethodQualifiers()
		paramCtx = ctx.MethodParamsMaybeUntyped()
		outCtx = ctx.MethodOutParams()
		throws = ctx.THROWS() != nil
	case *dmlex.MethodUnifiedDefinitionContext:
		nameCtx = ctx.Objident()
		qualCtx = ctx.MethodQualifiers()
		paramCtx = ctx.MethodParamsMaybeUntyped()
		outCtx = ctx.MethodOutParams()
		throws = ctx.THROWS() != nil
		isDefault = ctx.DEFAULT() != nil || ctx.DEFAULT_NEW() != nil
		if b.mode == ParseFull {
			bodyStart := InvalidSpan
			if ctx.LBRACE() != nil {
				bodyStart = b.tokSpan(ctx.LBRACE().GetSymbol())
			} else if ctx.LBRACE_NEW() != nil {
				bodyStart = b.tokSpan(ctx.LBRACE_NEW().GetSymbol())
			}
			bodyEnd := InvalidSpan
			if ctx.RBRACE() != nil {
				bodyEnd = b.tokSpan(ctx.RBRACE().GetSymbol())
			}
			body = &blockStmt{
				stmts:    b.buildStatements(ctx.AllStatement()),
				nodeSpan: spanMerge(bodyStart, bodyEnd),
			}
		} else {
			// Still record non-nil Body span marker for definition distinction.
			body = &blockStmt{nodeSpan: b.ruleSpan(ctx)}
		}
	default:
		return &badDecl{nodeSpan: b.ruleSpan(m)}
	}

	var quals MethodQualifiers
	if qualCtx != nil {
		quals = MethodQualifiers{
			shared:      qualCtx.SHARED() != nil,
			independent: qualCtx.INDEPENDENT() != nil,
			startup:     qualCtx.STARTUP() != nil,
			memoized:    qualCtx.MEMOIZED() != nil,
			inline:      qualCtx.INLINE() != nil,
		}
	}

	var params []ParamVar
	if paramCtx != nil {
		for _, p := range paramCtx.AllCdeclOrInline() {
			if pv := b.buildParamVar(p); pv != nil {
				params = append(params, pv)
			}
		}
	}

	var results []ParamVar
	if outCtx != nil && outCtx.Cdecl_list() != nil {
		for _, cd := range outCtx.Cdecl_list().AllCdecl() {
			fv := b.buildCdecl(cd)
			if fv == nil {
				continue
			}
			results = append(results, &paramVar{
				name:     fv.name,
				typ:      fv.typ,
				isConst:  fv.isConst,
				nodeSpan: fv.nodeSpan,
			})
		}
	}

	return &methodDecl{
		doc:        b.extractDocComment(m),
		name:       b.buildObjident(nameCtx),
		qualifiers: quals,
		params:     params,
		results:    results,
		throws:     throws,
		isDefault:  isDefault,
		body:       body,
		nodeSpan:   b.ruleSpan(m),
	}
}

func (b *builder) buildParamVar(ctx dmlex.ICdeclOrInlineContext) ParamVar {
	if ctx == nil {
		return nil
	}
	sp := b.ruleSpan(ctx)
	if ctx.INLINE() != nil {
		return &paramVar{
			name:     b.buildIdent(ctx.Ident()),
			isInline: true,
			nodeSpan: sp,
		}
	}
	if ctx.Ident() != nil && ctx.Cdecl() == nil {
		return &paramVar{
			name:     b.buildIdent(ctx.Ident()),
			nodeSpan: sp,
		}
	}
	if ctx.Cdecl() != nil {
		fv := b.buildCdecl(ctx.Cdecl())
		if fv != nil {
			return &paramVar{
				name:     fv.name,
				typ:      fv.typ,
				isConst:  fv.isConst,
				nodeSpan: sp,
			}
		}
	}
	return &paramVar{nodeSpan: sp}
}

func (b *builder) buildParamDecl(ctx dmlex.IParamContext) Decl {
	if ctx == nil {
		return nil
	}
	op := ParamAssignNone
	switch {
	case ctx.ASSIGN() != nil:
		op = ParamAssign
	case ctx.NEW_ASSIGN() != nil:
		op = ParamNewAssign
	case ctx.DEFAULT() != nil:
		op = ParamDefault
	case ctx.DEFAULT_NEW() != nil:
		op = ParamNewDefault
	}
	return &paramDecl{
		doc:      b.extractDocComment(ctx),
		name:     b.buildObjident(ctx.Objident()),
		isAuto:   ctx.AUTO() != nil,
		typ:      b.buildCtypedecl(ctx.Ctypedecl()),
		op:       op,
		value:    b.buildExprOrNil(ctx.Expression()),
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildSessionOrSaved(
	ctx dmlex.ISessionOrSavedStatementContext,
	parentObj dmlex.IObjectContext,
) *varDecl {
	if ctx == nil {
		return nil
	}
	decl := ctx.SessionOrSavedDecl()
	storage := StorageSession
	var vars []FieldVar
	var init Expr
	if decl != nil {
		if gk := decl.Global_decl_kind(); gk != nil && gk.SAVED() != nil {
			storage = StorageSaved
		}
		if cvar := decl.CvarDecl(); cvar != nil {
			vars = b.buildCvarDecls(cvar)
			if cvar.Initializer() != nil {
				init = b.buildInitializer(cvar.Initializer())
			}
		}
	}
	doc := b.extractDocComment(ctx)
	if doc == nil && parentObj != nil {
		doc = b.extractDocComment(parentObj)
	}
	return &varDecl{
		doc:      doc,
		storage:  storage,
		vars:     vars,
		init:     init,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildHookDecl(
	ctx dmlex.IHook_declContext,
	isShared bool,
) *hookDecl {
	if ctx == nil {
		return nil
	}
	var params []FieldVar
	if ctx.Cdecl_list() != nil {
		params = b.buildCdeclList(ctx.Cdecl_list())
	}
	var dims []Expr
	for _, e := range ctx.AllExpression() {
		if built := b.buildExprOrNil(e); built != nil {
			dims = append(dims, built)
		}
	}
	return &hookDecl{
		doc:      b.extractDocComment(ctx),
		isShared: isShared,
		params:   params,
		name:     b.buildIdent(ctx.Ident()),
		dims:     dims,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildTypedefDecl(
	ctx dmlex.ITypedefStatementContext,
) Decl {
	if ctx == nil {
		return nil
	}
	var fv FieldVar
	if built := b.buildCdecl(ctx.Cdecl()); built != nil {
		fv = built
	}
	return &typedefDecl{
		doc:      b.extractDocComment(ctx),
		varDecl:  fv,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildExternDecl(
	ctx dmlex.IExternStatementContext,
) Decl {
	if ctx == nil {
		return nil
	}
	var fv FieldVar
	if built := b.buildCdecl(ctx.Cdecl()); built != nil {
		fv = built
	}
	return &externDecl{
		doc:       b.extractDocComment(ctx),
		isTypedef: ctx.TYPEDEF() != nil,
		varDecl:   fv,
		nodeSpan:  b.ruleSpan(ctx),
	}
}

func (b *builder) buildConstantDecl(
	ctx dmlex.IConstantStatementContext,
) Decl {
	if ctx == nil {
		return nil
	}
	return &constantDecl{
		doc:      b.extractDocComment(ctx),
		name:     b.buildIdent(ctx.Ident()),
		value:    b.buildExprOrNil(ctx.Expression()),
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildLogGroupDecl(
	ctx dmlex.ILogGroupStatementContext,
) Decl {
	if ctx == nil {
		return nil
	}
	return &logGroupDecl{
		doc:      b.extractDocComment(ctx),
		name:     b.buildIdent(ctx.Ident()),
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildExportDecl(
	ctx dmlex.IExportStatementContext,
) Decl {
	if ctx == nil {
		return nil
	}
	var asExpr Expr
	if ctx.ExportAsExpression() != nil {
		asExpr = b.buildExprOrNil(ctx.ExportAsExpression().Expression())
	}
	return &exportDecl{
		doc:      b.extractDocComment(ctx),
		expr:     b.buildExprOrNil(ctx.Expression()),
		as:       asExpr,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildCCodeDecl(ctx dmlex.ICCodeBlockContext) Decl {
	if ctx == nil {
		return nil
	}
	kind := CCodeHeader
	switch {
	case ctx.HEADER2() != nil:
		kind = CCodeHeader2
	case ctx.FOOTER() != nil:
		kind = CCodeFooter
	}
	return &cCodeDecl{
		doc:      b.extractDocComment(ctx),
		kind:     kind,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildErrorDecl(ctx dmlex.IErrorStatementContext) Decl {
	if ctx == nil {
		return nil
	}
	var msg Expr
	if ctx.Bracketed_string_literal() != nil {
		msg = b.buildBracketedStringLiteral(ctx.Bracketed_string_literal())
	}
	return &errorDecl{
		doc:      b.extractDocComment(ctx),
		message:  msg,
		nodeSpan: b.ruleSpan(ctx),
	}
}
