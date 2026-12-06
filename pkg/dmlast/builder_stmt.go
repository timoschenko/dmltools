// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import (
	"github.com/timoschenko/dmltools/pkg/dmlex"
)

func (b *builder) buildStatements(stmts []dmlex.IStatementContext) []Stmt {
	if len(stmts) == 0 || b.mode != ParseFull {
		return nil
	}
	out := make([]Stmt, 0, len(stmts))
	for _, s := range stmts {
		if built := b.buildStatement(s); built != nil {
			out = append(out, built)
		}
	}
	return out
}

func (b *builder) buildStatement(ctx dmlex.IStatementContext) Stmt {
	if ctx == nil || b.mode != ParseFull {
		return nil
	}
	sp := b.ruleSpan(ctx)
	switch {
	case ctx.CompoundStatement() != nil:
		return b.buildCompoundStatement(ctx.CompoundStatement())
	case ctx.VariableStatement() != nil:
		return b.buildVariableStatement(ctx.VariableStatement())
	case ctx.IfStatement() != nil:
		return b.buildIfStatement(ctx.IfStatement())
	case ctx.SwitchStatement() != nil:
		return b.buildSwitchStatement(ctx.SwitchStatement())
	case ctx.ForLoopStatement() != nil:
		return b.buildForLoopStatement(ctx.ForLoopStatement())
	case ctx.ForeachStatement() != nil:
		return b.buildForeachStatement(ctx.ForeachStatement())
	case ctx.SelectStatement() != nil:
		return b.buildSelectStatement(ctx.SelectStatement())
	case ctx.WhileLoopStatement() != nil:
		return b.buildWhileLoopStatement(ctx.WhileLoopStatement())
	case ctx.DoWhileLoopStatement() != nil:
		return b.buildDoWhileLoopStatement(ctx.DoWhileLoopStatement())
	case ctx.TryStatement() != nil:
		return b.buildTryStatement(ctx.TryStatement())
	case ctx.AfterStatement() != nil:
		return b.buildAfterStatement(ctx.AfterStatement())
	case ctx.AssignStatement() != nil:
		return b.buildAssignStatement(ctx.AssignStatement(), sp)
	case ctx.Assignop() != nil:
		return b.buildAssignOpStmt(ctx.Assignop(), sp)
	case ctx.Expression() != nil:
		return &exprStmt{
			x:        b.buildExpression(ctx.Expression()),
			nodeSpan: sp,
		}
	case ctx.ReturnStatement() != nil:
		return b.buildReturnStatement(ctx.ReturnStatement())
	case ctx.GotoStatement() != nil:
		return b.buildGotoStatement(ctx.GotoStatement())
	case ctx.LogStatement() != nil:
		return b.buildLogStatement(ctx.LogStatement())
	case ctx.AssertStatement() != nil:
		return &assertStmt{
			cond: b.buildCondExpr(
				ctx.AssertStatement().ConditionExpression(),
			),
			nodeSpan: b.ruleSpan(ctx.AssertStatement()),
		}
	case ctx.DeleteStatement() != nil:
		return &deleteStmt{
			x:        b.buildExpression(ctx.DeleteStatement().Expression()),
			nodeSpan: b.ruleSpan(ctx.DeleteStatement()),
		}
	case ctx.ErrorStatement() != nil:
		var msg Expr
		if bsl := ctx.ErrorStatement().Bracketed_string_literal(); bsl != nil {
			msg = b.buildBracketedStringLiteral(bsl)
		}
		return &errorStmt{
			message:  msg,
			nodeSpan: b.ruleSpan(ctx.ErrorStatement()),
		}
	case ctx.WarningStatement() != nil:
		var msg Expr
		if bsl := ctx.WarningStatement().
			Bracketed_string_literal(); bsl != nil {
			msg = b.buildBracketedStringLiteral(bsl)
		}
		return &warningStmt{
			message:  msg,
			nodeSpan: b.ruleSpan(ctx.WarningStatement()),
		}
	case ctx.BreakStatement() != nil:
		return &breakStmt{nodeSpan: b.ruleSpan(ctx.BreakStatement())}
	case ctx.ContinueStatement() != nil:
		return &continueStmt{nodeSpan: b.ruleSpan(ctx.ContinueStatement())}
	case ctx.ThrowStatement() != nil:
		return &throwStmt{nodeSpan: b.ruleSpan(ctx.ThrowStatement())}
	case ctx.SEMI() != nil:
		return &emptyStmt{nodeSpan: sp}
	default:
		return &badStmt{nodeSpan: sp}
	}
}

func (b *builder) buildCondExpr(ce dmlex.IConditionExpressionContext) Expr {
	if ce == nil {
		return nil
	}
	return b.buildExprOrNil(ce.Expression())
}

func (b *builder) buildCompoundStatement(
	ctx dmlex.ICompoundStatementContext,
) BlockStmt {
	if ctx == nil {
		return nil
	}
	return &blockStmt{
		stmts:    b.buildStatements(ctx.AllStatement()),
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildVariableStatement(
	ctx dmlex.IVariableStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	vd := b.buildVariableDecl(ctx.VariableDecl())
	if vd == nil {
		return &badStmt{nodeSpan: b.ruleSpan(ctx)}
	}
	sp := b.ruleSpan(ctx)
	vd.nodeSpan = sp
	return &declStmt{
		decl:     vd,
		nodeSpan: sp,
	}
}

func (b *builder) buildVariableDecl(
	ctx dmlex.IVariableDeclContext,
) *varDecl {
	if ctx == nil {
		return nil
	}
	storage := StorageLocal
	if lk := ctx.Local_decl_kind(); lk != nil {
		switch {
		case lk.SESSION() != nil:
			storage = StorageSession
		case lk.SAVED() != nil:
			storage = StorageSaved
		case lk.STATIC() != nil:
			storage = StorageStatic
		}
	}
	var vars []FieldVar
	var init Expr
	if cvar := ctx.CvarDecl(); cvar != nil {
		vars = b.buildCvarDecls(cvar)
		if cvar.Initializer() != nil {
			init = b.buildInitializer(cvar.Initializer())
		}
	}
	return &varDecl{
		storage:  storage,
		vars:     vars,
		init:     init,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildIfStatement(ctx dmlex.IIfStatementContext) Stmt {
	if ctx == nil {
		return nil
	}
	var elseStmt Stmt
	if ctx.ElseStatement() != nil && ctx.ElseStatement().Statement() != nil {
		elseStmt = b.buildStatement(ctx.ElseStatement().Statement())
	}
	return &ifStmt{
		isPreproc: ctx.HASH_IF() != nil,
		cond:      b.buildCondExpr(ctx.ConditionExpression()),
		body:      b.buildStatement(ctx.Statement()),
		elseStmt:  elseStmt,
		nodeSpan:  b.ruleSpan(ctx),
	}
}

func (b *builder) buildSwitchStatement(
	ctx dmlex.ISwitchStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	return &switchStmt{
		cond:     b.buildExpression(ctx.Expression()),
		stmts:    b.buildSwitchBody(ctx.SwitchBodyStatement()),
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildSwitchBody(
	ctx dmlex.ISwitchBodyStatementContext,
) []Stmt {
	if ctx == nil {
		return nil
	}
	raw := ctx.AllCaseStatement()
	out := make([]Stmt, 0, len(raw))
	for _, cs := range raw {
		if cs == nil {
			continue
		}
		if cs.CaseOrDefaultStatement() != nil {
			cod := cs.CaseOrDefaultStatement()
			out = append(out, &caseClause{
				value:     b.buildExpression(cod.Expression()),
				isDefault: cod.DEFAULT() != nil,
				stmts:     b.buildStatements(cs.AllStatement()),
				nodeSpan:  b.ruleSpan(cs),
			})
		} else if hif := cs.SwitchBodyHashIfStatement(); hif != nil {
			if stmt := b.buildSwitchHashIf(
				hif,
				cs.AllStatement(),
				b.ruleSpan(cs),
			); stmt != nil {
				out = append(out, stmt)
			}
		}
	}
	return out
}

func (b *builder) buildSwitchHashIf(
	hif dmlex.ISwitchBodyHashIfStatementContext,
	trailing []dmlex.IStatementContext,
	fullSpan Span,
) Stmt {
	if hif == nil {
		return nil
	}
	bodyStmts := b.buildSwitchBody(hif.SwitchBodyStatement())
	bodyStmts = append(bodyStmts, b.buildStatements(trailing)...)
	bodySpan := b.ruleSpan(hif)
	if len(trailing) > 0 && len(bodyStmts) > 0 {
		bodySpan = spanMerge(bodySpan, bodyStmts[len(bodyStmts)-1].Span())
	}
	nodeSpan := spanMerge(bodySpan, fullSpan)
	var elseStmt Stmt
	if hes := hif.SwitchBodyHashElseStatement(); hes != nil &&
		hes.SwitchBodyStatement() != nil {
		elseStmt = &blockStmt{
			stmts:    b.buildSwitchBody(hes.SwitchBodyStatement()),
			nodeSpan: b.ruleSpan(hes),
		}
	}
	return &ifStmt{
		isPreproc: true,
		cond:      b.buildCondExpr(hif.ConditionExpression()),
		body: &blockStmt{
			stmts:    bodyStmts,
			nodeSpan: bodySpan,
		},
		elseStmt: elseStmt,
		nodeSpan: nodeSpan,
	}
}

func (b *builder) buildInnerForLoopStmts(
	inners []dmlex.IInnerForLoopStatementContext,
) []Stmt {
	out := make([]Stmt, 0, len(inners))
	for _, in := range inners {
		if in == nil {
			continue
		}
		sp := b.ruleSpan(in)
		switch {
		case in.AssignStatement() != nil:
			out = append(out, b.buildAssignStatement(in.AssignStatement(), sp))
		case in.Assignop() != nil:
			out = append(out, b.buildAssignOpStmt(in.Assignop(), sp))
		case in.Expression() != nil:
			out = append(out, &exprStmt{
				x:        b.buildExpression(in.Expression()),
				nodeSpan: sp,
			})
		}
	}
	return out
}

func (b *builder) buildForLoopStatement(
	ctx dmlex.IForLoopStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	var initStmts []Stmt
	if initCtx := ctx.ForLoopInitStatement(); initCtx != nil {
		if initCtx.VariableDecl() != nil {
			if vd := b.buildVariableDecl(initCtx.VariableDecl()); vd != nil {
				initStmts = append(initStmts, &declStmt{
					decl:     vd,
					nodeSpan: vd.Span(),
				})
			}
		} else {
			initStmts = b.buildInnerForLoopStmts(
				initCtx.AllInnerForLoopStatement(),
			)
		}
	}
	var postStmts []Stmt
	if stepCtx := ctx.ForLoopStepStatement(); stepCtx != nil {
		postStmts = b.buildInnerForLoopStmts(
			stepCtx.AllInnerForLoopStatement(),
		)
	}
	var body Stmt
	if ctx.LoopStatement() != nil {
		body = b.buildStatement(ctx.LoopStatement().Statement())
	}
	return &forStmt{
		init:     initStmts,
		cond:     b.buildCondExpr(ctx.ConditionExpression()),
		post:     postStmts,
		body:     body,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildForeachStatement(
	ctx dmlex.IForeachStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	fullSpan := b.ruleSpan(ctx)
	scopeSpan := fullSpan
	var body Stmt
	if ctx.LoopStatement() != nil {
		scopeSpan = b.ruleSpan(ctx.LoopStatement())
		body = b.buildStatement(ctx.LoopStatement().Statement())
	}
	return &foreachStmt{
		isPreproc: ctx.HASH_FOREACH() != nil,
		varIdent:  b.buildIdent(ctx.Ident()),
		iter:      b.buildExpression(ctx.Expression()),
		body:      body,
		scopeSpan: scopeSpan,
		nodeSpan:  fullSpan,
	}
}

func (b *builder) buildSelectStatement(
	ctx dmlex.ISelectStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	fullSpan := b.ruleSpan(ctx)
	scopeSpan := fullSpan
	switch {
	case ctx.WHERE() != nil:
		scopeSpan.start = b.tokSpan(ctx.WHERE().GetSymbol()).start
	case ctx.ConditionExpression() != nil:
		scopeSpan.start = b.ruleSpan(ctx.ConditionExpression()).start
	}
	var body Stmt
	if ctx.LoopStatement() != nil {
		loopSpan := b.ruleSpan(ctx.LoopStatement())
		if loopSpan.IsValid() {
			scopeSpan.end = loopSpan.end
		}
		body = b.buildStatement(ctx.LoopStatement().Statement())
	}
	var elseStmt Stmt
	if ctx.ElseStatement() != nil {
		elseStmt = b.buildStatement(ctx.ElseStatement().Statement())
	}
	return &selectStmt{
		isPreproc: ctx.HASH_SELECT() != nil,
		varIdent:  b.buildIdent(ctx.Ident()),
		iter:      b.buildExpression(ctx.Expression()),
		where:     b.buildCondExpr(ctx.ConditionExpression()),
		body:      body,
		elseStmt:  elseStmt,
		scopeSpan: scopeSpan,
		nodeSpan:  fullSpan,
	}
}

func (b *builder) buildWhileLoopStatement(
	ctx dmlex.IWhileLoopStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	var body Stmt
	if ctx.LoopStatement() != nil {
		body = b.buildStatement(ctx.LoopStatement().Statement())
	}
	return &whileStmt{
		cond:     b.buildCondExpr(ctx.ConditionExpression()),
		body:     body,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildDoWhileLoopStatement(
	ctx dmlex.IDoWhileLoopStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	var body Stmt
	if ctx.LoopStatement() != nil {
		body = b.buildStatement(ctx.LoopStatement().Statement())
	}
	return &doWhileStmt{
		body:     body,
		cond:     b.buildCondExpr(ctx.ConditionExpression()),
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildTryStatement(ctx dmlex.ITryStatementContext) Stmt {
	if ctx == nil {
		return nil
	}
	var catchStmt Stmt
	if ctx.CatchStatement() != nil {
		catchStmt = b.buildStatement(ctx.CatchStatement().Statement())
	}
	return &tryStmt{
		body:     b.buildStatement(ctx.Statement()),
		catch:    catchStmt,
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildAfterStatement(
	ctx dmlex.IAfterStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	sp := b.ruleSpan(ctx)
	a := &afterStmt{
		unitSpan:   InvalidSpan,
		unitTokIdx: -1,
		arrowSpan:  InvalidSpan,
		call:       b.buildExpression(ctx.Expression()),
		scopeSpan:  InvalidSpan,
		nodeSpan:   sp,
	}
	cond := ctx.AfterDelayCondition()
	if cond == nil {
		return a
	}
	a.delay = b.buildExpression(cond.Expression())
	if cond.IDENTIFIER() != nil {
		if tok := cond.IDENTIFIER().GetSymbol(); tok != nil {
			a.unit = tok.GetText()
			a.unitSpan = b.tokSpan(tok)
			a.unitTokIdx = b.mapTokIdx(tok)
		}
	}
	if cond.ARROW() != nil {
		a.hasArrow = true
		a.arrowSpan = b.tokSpan(cond.ARROW().GetSymbol())
		a.scopeSpan = Span{start: a.arrowSpan.start, end: sp.end}
		if id := b.buildIdent(cond.Ident()); id != nil {
			a.hookArgs = append(a.hookArgs, id)
		}
		if cond.IdentList() != nil {
			a.hookArgs = append(
				a.hookArgs,
				b.buildIdentList(cond.IdentList())...)
		}
	}
	return a
}

func (b *builder) buildAssignStatement(
	ctx dmlex.IAssignStatementContext,
	sp Span,
) Stmt {
	if ctx == nil {
		return nil
	}
	if ctx.Tuple_literal() != nil {
		var lhs []Expr
		if ctx.Tuple_literal().Expression() != nil {
			lhs = append(
				lhs,
				b.buildExpression(ctx.Tuple_literal().Expression()),
			)
		}
		if ctx.Tuple_literal().Expression_list_ntc_nonempty() != nil {
			lhs = append(
				lhs,
				b.buildExpressionListNtc(
					ctx.Tuple_literal().Expression_list_ntc_nonempty(),
				)...,
			)
		}
		return &assignStmt{
			lhs:      lhs,
			isTuple:  true,
			rhs:      b.buildInitializer(ctx.Initializer()),
			nodeSpan: sp,
		}
	}
	var lhs []Expr
	var rhs Expr
	chain := ctx.Assign_chain()
	for chain != nil {
		if chain.Expression() != nil {
			lhs = append(lhs, b.buildExpression(chain.Expression()))
		}
		if chain.Initializer() != nil {
			rhs = b.buildInitializer(chain.Initializer())
			break
		}
		chain = chain.Assign_chain()
	}
	return &assignStmt{
		lhs:      lhs,
		rhs:      rhs,
		nodeSpan: sp,
	}
}

func (b *builder) buildAssignOpStmt(
	ctx dmlex.IAssignopContext,
	sp Span,
) Stmt {
	if ctx == nil {
		return nil
	}
	op := TokenUnknown
	if ctx.GetOp() != nil {
		op = mapTokenKind(dmlex.GetTokenType(ctx.GetOp()))
	}
	return &assignOpStmt{
		lhs:      b.buildExpression(ctx.Expression(0)),
		op:       op,
		rhs:      b.buildExpression(ctx.Expression(1)),
		nodeSpan: sp,
	}
}

func (b *builder) buildReturnStatement(
	ctx dmlex.IReturnStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	return &returnStmt{
		result:   b.buildInitializer(ctx.Initializer()),
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildGotoStatement(
	ctx dmlex.IGotoStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	return &gotoStmt{
		label:    b.buildIdent(ctx.Ident()),
		nodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildLogStatement(
	ctx dmlex.ILogStatementContext,
) Stmt {
	if ctx == nil {
		return nil
	}
	l := &logStmt{
		kindTokIdx: -1,
		kindSpan:   InvalidSpan,
		nodeSpan:   b.ruleSpan(ctx),
	}
	if lk := ctx.LogKind(); lk != nil {
		l.kindSpan = b.ruleSpan(lk)
		l.kindText = lk.GetText()
		if lk.IDENTIFIER() != nil {
			tok := lk.IDENTIFIER().GetSymbol()
			l.kindTokIdx = b.mapTokIdx(tok)
			l.kindIsIdent = true
		} else if lk.Utf8_sconst() != nil {
			l.kindIsString = true
			if tok := lk.GetStart(); tok != nil {
				l.kindTokIdx = b.mapTokIdx(tok)
			}
		} else if tok := lk.GetStart(); tok != nil {
			l.kindTokIdx = b.mapTokIdx(tok)
		}
	}
	if ll := ctx.LogLevel(); ll != nil {
		l.level = b.buildExpression(ll.Expression())
		if tl := ll.ThenLevel(); tl != nil {
			l.thenLevel = b.buildExpression(tl.Expression())
		}
	}
	if lg := ctx.LogGroup(); lg != nil {
		l.group = b.buildExpression(lg.Expression())
	}
	if lf := ctx.LogFormatString(); lf != nil {
		l.format = b.buildBracketedStringLiteral(lf.Bracketed_string_literal())
	}
	if ctx.Expression_list_ntc_nonempty() != nil {
		l.args = b.buildExpressionListNtc(ctx.Expression_list_ntc_nonempty())
	}
	return l
}
