// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"github.com/timoschenko/dmltools/pkg/dmlex"
)

func (b *builder) buildVersionDecl(ctx dmlex.IDmlTagContext) *VersionDecl {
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
	return &VersionDecl{
		Version:       ver,
		VersionSpan:   verSpan,
		VersionTokIdx: verTokIdx,
		NodeSpan:      b.ruleSpan(ctx),
	}
}

func (b *builder) buildProvisionalDecl(
	ctx dmlex.IProvisionalTagContext,
) *ProvisionalDecl {
	if ctx == nil {
		return nil
	}
	return &ProvisionalDecl{
		Features: b.buildIdentList(ctx.IdentList()),
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildDeviceDecl(ctx dmlex.IDeviceTagContext) *DeviceDecl {
	if ctx == nil {
		return nil
	}
	kwSpan := InvalidSpan
	kwTokIdx := -1
	if dev := ctx.DEVICE(); dev != nil {
		kwSpan = b.tokSpan(dev.GetSymbol())
		kwTokIdx = b.mapTokIdx(dev.GetSymbol())
	}
	return &DeviceDecl{
		Doc:           b.extractDocComment(ctx),
		Name:          b.buildObjident(ctx.Objident()),
		KeywordSpan:   kwSpan,
		KeywordTokIdx: kwTokIdx,
		NodeSpan:      b.ruleSpan(ctx),
	}
}

func (b *builder) buildBitorderDecl(
	ctx dmlex.IBitorderTagContext,
) *BitorderDecl {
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
	return &BitorderDecl{
		Endian:       endian,
		EndianSpan:   endianSpan,
		EndianTokIdx: endianTokIdx,
		NodeSpan:     b.ruleSpan(ctx),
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
		return &BadDecl{NodeSpan: sp}
	}
}

func (b *builder) buildImportDecl(
	ctx dmlex.IImportStatementContext,
) *ImportDecl {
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
	return &ImportDecl{
		Doc:      b.extractDocComment(ctx),
		Path:     clean,
		RawPath:  raw,
		PathSpan: pathSpan,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildToplevelIf(ctx dmlex.IToplevelIfContext) *IfDecl {
	if ctx == nil {
		return nil
	}
	var body []Decl
	if tis := ctx.ToplevelIfStatement(); tis != nil &&
		tis.DeviceStatements() != nil {
		body = b.buildDeviceStatements(tis.DeviceStatements())
	}
	var elseIf *IfDecl
	var elseDecls []Decl
	if tes := ctx.ToplevelElseStatement(); tes != nil {
		if tes.DeviceStatements() != nil {
			elseDecls = b.buildDeviceStatements(tes.DeviceStatements())
		} else if tes.ToplevelIf() != nil {
			elseIf = b.buildToplevelIf(tes.ToplevelIf())
		}
	}
	return &IfDecl{
		Doc:      b.extractDocComment(ctx),
		Cond:     b.buildCondExpr(ctx.ConditionExpression()),
		Body:     body,
		ElseIf:   elseIf,
		Else:     elseDecls,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildTemplateDecl(
	ctx dmlex.ITemplateStatementContext,
) *TemplateDecl {
	if ctx == nil {
		return nil
	}
	var tmpls []*Ident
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
					hd.NodeSpan = b.ruleSpan(tb)
					if hd.Doc == nil {
						hd.Doc = b.extractDocComment(tb)
					}
				}
				decls = append(decls, hd)
			}
		}
	}
	return &TemplateDecl{
		Doc:       b.extractDocComment(ctx),
		Name:      b.buildObjident(ctx.Objident()),
		Templates: tmpls,
		Body:      decls,
		NodeSpan:  b.ruleSpan(ctx),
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
		return b.buildSessionOrSaved(obj.SessionOrSavedStatement(), obj)
	case obj.Hook_decl() != nil:
		return b.buildHookDecl(obj.Hook_decl(), false)
	default:
		return &BadDecl{NodeSpan: b.ruleSpan(obj)}
	}
}

func (b *builder) buildObjectDecl(
	ctx dmlex.IObject_declContext,
	parentObj dmlex.IObjectContext,
) *ObjectDecl {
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

	var dims []*ArrayDim
	if al := ctx.Array_list(); al != nil {
		for _, ad := range al.AllArraydef() {
			if ad == nil {
				continue
			}
			dims = append(dims, &ArrayDim{
				Index:      b.buildIdent(ad.Ident()),
				Bound:      b.buildExprOrNil(ad.Expression()),
				IsEllipsis: ad.ELLIPSIS() != nil,
				NodeSpan:   b.ruleSpan(ad),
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
	var bitrange *Bitrange
	if ctx.BitrangeDecl() != nil {
		bitrange = b.buildBitrange(ctx.BitrangeDecl())
	}

	var tmpls []*Ident
	var body []Decl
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
				body = append(body, d)
			}
		}
	}

	doc := b.extractDocComment(ctx)
	if doc == nil && parentObj != nil {
		doc = b.extractDocComment(parentObj)
	}

	return &ObjectDecl{
		Doc:       doc,
		Kind:      kind,
		In:        ctx.IN() != nil,
		Name:      b.buildObjident(ctx.Objident()),
		Dims:      dims,
		Size:      sizeExpr,
		Offset:    offsetExpr,
		Bitrange:  bitrange,
		Templates: tmpls,
		Desc:      desc,
		Body:      body,
		HasBody:   hasBody,
		NodeSpan:  b.ruleSpan(ctx),
	}
}

func (b *builder) buildBitrange(ctx dmlex.IBitrangeDeclContext) *Bitrange {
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
	return &Bitrange{
		MSB:      msb,
		LSB:      lsb,
		NodeSpan: b.ruleSpan(ctx),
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
		return &BadDecl{NodeSpan: b.ruleSpan(stmt)}
	}
}

func (b *builder) buildObjectIf(ctx dmlex.IObjectIfContext) *IfDecl {
	if ctx == nil {
		return nil
	}
	var body []Decl
	if ois := ctx.ObjectIfStatement(); ois != nil {
		for _, os := range ois.AllObjectStatement() {
			if d := b.buildObjectStatement(os); d != nil {
				body = append(body, d)
			}
		}
	}
	var elseIf *IfDecl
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
	return &IfDecl{
		Doc:      b.extractDocComment(ctx),
		Cond:     b.buildCondExpr(ctx.ConditionExpression()),
		Body:     body,
		ElseIf:   elseIf,
		Else:     elseDecls,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildInEachDecl(
	ctx dmlex.IIneachStatementContext,
) *InEachDecl {
	if ctx == nil {
		return nil
	}
	var tmpls []*Ident
	var paren bool
	tmplsSpan := InvalidSpan
	if il := ctx.IstemplateList(); il != nil {
		tmpls = b.buildObjidentList(il.AllObjident())
		paren = il.LPAREN() != nil
		tmplsSpan = b.ruleSpan(il)
	}
	raw := ctx.AllObjectStatement()
	body := make([]Decl, 0, len(raw))
	for _, os := range raw {
		if d := b.buildObjectStatement(os); d != nil {
			body = append(body, d)
		}
	}
	return &InEachDecl{
		Doc:           b.extractDocComment(ctx),
		Templates:     tmpls,
		Paren:         paren,
		TemplatesSpan: tmplsSpan,
		Body:          body,
		NodeSpan:      b.ruleSpan(ctx),
	}
}

func (b *builder) buildIsTemplateDecl(
	ctx dmlex.IIstemplateStatementContext,
) *IsTemplateDecl {
	if ctx == nil {
		return nil
	}
	var tmpls []*Ident
	if ctx.IstemplateExpr() != nil &&
		ctx.IstemplateExpr().IstemplateList() != nil {
		tmpls = b.buildObjidentList(
			ctx.IstemplateExpr().IstemplateList().AllObjident(),
		)
	}
	return &IsTemplateDecl{
		Doc:       b.extractDocComment(ctx),
		Templates: tmpls,
		NodeSpan:  b.ruleSpan(ctx),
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
		body      *BlockStmt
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
			body = &BlockStmt{
				List:     b.buildStatements(ctx.AllStatement()),
				NodeSpan: spanMerge(bodyStart, bodyEnd),
			}
		} else {
			// Still record non-nil Body span marker for definition distinction.
			body = &BlockStmt{NodeSpan: b.ruleSpan(ctx)}
		}
	default:
		return &BadDecl{NodeSpan: b.ruleSpan(m)}
	}

	var quals MethodQualifiers
	if qualCtx != nil {
		quals = MethodQualifiers{
			Shared:      qualCtx.SHARED() != nil,
			Independent: qualCtx.INDEPENDENT() != nil,
			Startup:     qualCtx.STARTUP() != nil,
			Memoized:    qualCtx.MEMOIZED() != nil,
			Inline:      qualCtx.INLINE() != nil,
		}
	}

	var params []*ParamVar
	if paramCtx != nil {
		for _, p := range paramCtx.AllCdeclOrInline() {
			if pv := b.buildParamVar(p); pv != nil {
				params = append(params, pv)
			}
		}
	}

	var results []*ParamVar
	if outCtx != nil && outCtx.Cdecl_list() != nil {
		for _, cd := range outCtx.Cdecl_list().AllCdecl() {
			fv := b.buildCdecl(cd)
			if fv == nil {
				continue
			}
			results = append(results, &ParamVar{
				Name:     fv.Name,
				Type:     fv.Type,
				IsConst:  fv.IsConst,
				NodeSpan: fv.NodeSpan,
			})
		}
	}

	return &MethodDecl{
		Doc:        b.extractDocComment(m),
		Name:       b.buildObjident(nameCtx),
		Qualifiers: quals,
		Params:     params,
		Results:    results,
		Throws:     throws,
		Default:    isDefault,
		Body:       body,
		NodeSpan:   b.ruleSpan(m),
	}
}

func (b *builder) buildParamVar(ctx dmlex.ICdeclOrInlineContext) *ParamVar {
	if ctx == nil {
		return nil
	}
	sp := b.ruleSpan(ctx)
	if ctx.INLINE() != nil {
		return &ParamVar{
			Name:     b.buildIdent(ctx.Ident()),
			IsInline: true,
			NodeSpan: sp,
		}
	}
	if ctx.Ident() != nil && ctx.Cdecl() == nil {
		return &ParamVar{
			Name:     b.buildIdent(ctx.Ident()),
			NodeSpan: sp,
		}
	}
	if ctx.Cdecl() != nil {
		fv := b.buildCdecl(ctx.Cdecl())
		if fv != nil {
			return &ParamVar{
				Name:     fv.Name,
				Type:     fv.Type,
				IsConst:  fv.IsConst,
				NodeSpan: sp,
			}
		}
	}
	return &ParamVar{NodeSpan: sp}
}

func (b *builder) buildParamDecl(ctx dmlex.IParamContext) *ParamDecl {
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
	return &ParamDecl{
		Doc:      b.extractDocComment(ctx),
		Name:     b.buildObjident(ctx.Objident()),
		IsAuto:   ctx.AUTO() != nil,
		Type:     b.buildCtypedecl(ctx.Ctypedecl()),
		Op:       op,
		Value:    b.buildExprOrNil(ctx.Expression()),
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildSessionOrSaved(
	ctx dmlex.ISessionOrSavedStatementContext,
	parentObj dmlex.IObjectContext,
) *VarDecl {
	if ctx == nil {
		return nil
	}
	decl := ctx.SessionOrSavedDecl()
	storage := StorageSession
	var vars []*FieldVar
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
	return &VarDecl{
		Doc:      doc,
		Storage:  storage,
		Vars:     vars,
		Init:     init,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildHookDecl(
	ctx dmlex.IHook_declContext,
	isShared bool,
) *HookDecl {
	if ctx == nil {
		return nil
	}
	var params []*FieldVar
	if ctx.Cdecl_list() != nil {
		params = b.buildCdeclList(ctx.Cdecl_list())
	}
	var dims []Expr
	for _, e := range ctx.AllExpression() {
		if built := b.buildExprOrNil(e); built != nil {
			dims = append(dims, built)
		}
	}
	return &HookDecl{
		Doc:      b.extractDocComment(ctx),
		IsShared: isShared,
		Params:   params,
		Name:     b.buildIdent(ctx.Ident()),
		Dims:     dims,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildTypedefDecl(
	ctx dmlex.ITypedefStatementContext,
) *TypedefDecl {
	if ctx == nil {
		return nil
	}
	return &TypedefDecl{
		Doc:      b.extractDocComment(ctx),
		Var:      b.buildCdecl(ctx.Cdecl()),
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildExternDecl(
	ctx dmlex.IExternStatementContext,
) *ExternDecl {
	if ctx == nil {
		return nil
	}
	return &ExternDecl{
		Doc:       b.extractDocComment(ctx),
		IsTypedef: ctx.TYPEDEF() != nil,
		Var:       b.buildCdecl(ctx.Cdecl()),
		NodeSpan:  b.ruleSpan(ctx),
	}
}

func (b *builder) buildConstantDecl(
	ctx dmlex.IConstantStatementContext,
) *ConstantDecl {
	if ctx == nil {
		return nil
	}
	return &ConstantDecl{
		Doc:      b.extractDocComment(ctx),
		Name:     b.buildIdent(ctx.Ident()),
		Value:    b.buildExprOrNil(ctx.Expression()),
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildLogGroupDecl(
	ctx dmlex.ILogGroupStatementContext,
) *LogGroupDecl {
	if ctx == nil {
		return nil
	}
	return &LogGroupDecl{
		Doc:      b.extractDocComment(ctx),
		Name:     b.buildIdent(ctx.Ident()),
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildExportDecl(
	ctx dmlex.IExportStatementContext,
) *ExportDecl {
	if ctx == nil {
		return nil
	}
	var asExpr Expr
	if ctx.ExportAsExpression() != nil {
		asExpr = b.buildExprOrNil(ctx.ExportAsExpression().Expression())
	}
	return &ExportDecl{
		Doc:      b.extractDocComment(ctx),
		Expr:     b.buildExprOrNil(ctx.Expression()),
		As:       asExpr,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildCCodeDecl(ctx dmlex.ICCodeBlockContext) *CCodeDecl {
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
	return &CCodeDecl{
		Doc:      b.extractDocComment(ctx),
		Kind:     kind,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildErrorDecl(ctx dmlex.IErrorStatementContext) *ErrorDecl {
	if ctx == nil {
		return nil
	}
	var msg Expr
	if ctx.Bracketed_string_literal() != nil {
		msg = b.buildBracketedStringLiteral(ctx.Bracketed_string_literal())
	}
	return &ErrorDecl{
		Doc:      b.extractDocComment(ctx),
		Message:  msg,
		NodeSpan: b.ruleSpan(ctx),
	}
}
