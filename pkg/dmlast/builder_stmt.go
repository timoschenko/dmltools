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
		return &ExprStmt{
			X:        b.buildExpression(ctx.Expression()),
			NodeSpan: sp,
		}
	case ctx.ReturnStatement() != nil:
		return b.buildReturnStatement(ctx.ReturnStatement())
	case ctx.GotoStatement() != nil:
		return b.buildGotoStatement(ctx.GotoStatement())
	case ctx.LogStatement() != nil:
		return b.buildLogStatement(ctx.LogStatement())
	case ctx.AssertStatement() != nil:
		return &AssertStmt{
			Cond: b.buildCondExpr(
				ctx.AssertStatement().ConditionExpression(),
			),
			NodeSpan: b.ruleSpan(ctx.AssertStatement()),
		}
	case ctx.DeleteStatement() != nil:
		return &DeleteStmt{
			X:        b.buildExpression(ctx.DeleteStatement().Expression()),
			NodeSpan: b.ruleSpan(ctx.DeleteStatement()),
		}
	case ctx.ErrorStatement() != nil:
		var msg Expr
		if bsl := ctx.ErrorStatement().Bracketed_string_literal(); bsl != nil {
			msg = b.buildBracketedStringLiteral(bsl)
		}
		return &ErrorStmt{
			Message:  msg,
			NodeSpan: b.ruleSpan(ctx.ErrorStatement()),
		}
	case ctx.WarningStatement() != nil:
		var msg Expr
		if bsl := ctx.WarningStatement().
			Bracketed_string_literal(); bsl != nil {
			msg = b.buildBracketedStringLiteral(bsl)
		}
		return &WarningStmt{
			Message:  msg,
			NodeSpan: b.ruleSpan(ctx.WarningStatement()),
		}
	case ctx.BreakStatement() != nil:
		return &BreakStmt{NodeSpan: b.ruleSpan(ctx.BreakStatement())}
	case ctx.ContinueStatement() != nil:
		return &ContinueStmt{NodeSpan: b.ruleSpan(ctx.ContinueStatement())}
	case ctx.ThrowStatement() != nil:
		return &ThrowStmt{NodeSpan: b.ruleSpan(ctx.ThrowStatement())}
	case ctx.SEMI() != nil:
		return &EmptyStmt{NodeSpan: sp}
	default:
		return &BadStmt{NodeSpan: sp}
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
) *BlockStmt {
	if ctx == nil {
		return nil
	}
	return &BlockStmt{
		List:     b.buildStatements(ctx.AllStatement()),
		NodeSpan: b.ruleSpan(ctx),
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
		return &BadStmt{NodeSpan: b.ruleSpan(ctx)}
	}
	sp := b.ruleSpan(ctx)
	vd.NodeSpan = sp
	return &DeclStmt{
		Decl:     vd,
		NodeSpan: sp,
	}
}

func (b *builder) buildVariableDecl(ctx dmlex.IVariableDeclContext) *VarDecl {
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
	var vars []*FieldVar
	var init Expr
	if cvar := ctx.CvarDecl(); cvar != nil {
		vars = b.buildCvarDecls(cvar)
		if cvar.Initializer() != nil {
			init = b.buildInitializer(cvar.Initializer())
		}
	}
	return &VarDecl{
		Storage:  storage,
		Vars:     vars,
		Init:     init,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildIfStatement(ctx dmlex.IIfStatementContext) *IfStmt {
	if ctx == nil {
		return nil
	}
	var elseStmt Stmt
	if ctx.ElseStatement() != nil && ctx.ElseStatement().Statement() != nil {
		elseStmt = b.buildStatement(ctx.ElseStatement().Statement())
	}
	return &IfStmt{
		IsPreproc: ctx.HASH_IF() != nil,
		Cond:      b.buildCondExpr(ctx.ConditionExpression()),
		Body:      b.buildStatement(ctx.Statement()),
		Else:      elseStmt,
		NodeSpan:  b.ruleSpan(ctx),
	}
}

func (b *builder) buildSwitchStatement(
	ctx dmlex.ISwitchStatementContext,
) *SwitchStmt {
	if ctx == nil {
		return nil
	}
	return &SwitchStmt{
		Cond:     b.buildExpression(ctx.Expression()),
		Body:     b.buildSwitchBody(ctx.SwitchBodyStatement()),
		NodeSpan: b.ruleSpan(ctx),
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
			out = append(out, &CaseClause{
				Value:     b.buildExpression(cod.Expression()),
				IsDefault: cod.DEFAULT() != nil,
				Body:      b.buildStatements(cs.AllStatement()),
				NodeSpan:  b.ruleSpan(cs),
			})
		} else if hif := cs.SwitchBodyHashIfStatement(); hif != nil {
			if stmt := b.buildSwitchHashIf(
				hif,
				cs.AllStatement(),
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
) Stmt {
	if hif == nil {
		return nil
	}
	bodyStmts := b.buildSwitchBody(hif.SwitchBodyStatement())
	bodyStmts = append(bodyStmts, b.buildStatements(trailing)...)
	var elseStmt Stmt
	if hes := hif.SwitchBodyHashElseStatement(); hes != nil &&
		hes.SwitchBodyStatement() != nil {
		elseStmt = &BlockStmt{
			List:     b.buildSwitchBody(hes.SwitchBodyStatement()),
			NodeSpan: b.ruleSpan(hes),
		}
	}
	return &IfStmt{
		IsPreproc: true,
		Cond:      b.buildCondExpr(hif.ConditionExpression()),
		Body: &BlockStmt{
			List:     bodyStmts,
			NodeSpan: b.ruleSpan(hif),
		},
		Else:     elseStmt,
		NodeSpan: b.ruleSpan(hif),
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
			out = append(out, &ExprStmt{
				X:        b.buildExpression(in.Expression()),
				NodeSpan: sp,
			})
		}
	}
	return out
}

func (b *builder) buildForLoopStatement(
	ctx dmlex.IForLoopStatementContext,
) *ForStmt {
	if ctx == nil {
		return nil
	}
	var initStmts []Stmt
	if initCtx := ctx.ForLoopInitStatement(); initCtx != nil {
		if initCtx.VariableDecl() != nil {
			if vd := b.buildVariableDecl(initCtx.VariableDecl()); vd != nil {
				initStmts = append(initStmts, &DeclStmt{
					Decl:     vd,
					NodeSpan: vd.Span(),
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
	return &ForStmt{
		Init:     initStmts,
		Cond:     b.buildCondExpr(ctx.ConditionExpression()),
		Post:     postStmts,
		Body:     body,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildForeachStatement(
	ctx dmlex.IForeachStatementContext,
) *ForeachStmt {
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
	return &ForeachStmt{
		IsPreproc: ctx.HASH_FOREACH() != nil,
		Var:       b.buildIdent(ctx.Ident()),
		Iter:      b.buildExpression(ctx.Expression()),
		Body:      body,
		ScopeSpan: scopeSpan,
		NodeSpan:  fullSpan,
	}
}

func (b *builder) buildSelectStatement(
	ctx dmlex.ISelectStatementContext,
) *SelectStmt {
	if ctx == nil {
		return nil
	}
	fullSpan := b.ruleSpan(ctx)
	scopeSpan := fullSpan
	switch {
	case ctx.WHERE() != nil:
		scopeSpan.Start = b.tokSpan(ctx.WHERE().GetSymbol()).Start
	case ctx.ConditionExpression() != nil:
		scopeSpan.Start = b.ruleSpan(ctx.ConditionExpression()).Start
	}
	var body Stmt
	if ctx.LoopStatement() != nil {
		loopSpan := b.ruleSpan(ctx.LoopStatement())
		if loopSpan.IsValid() {
			scopeSpan.End = loopSpan.End
		}
		body = b.buildStatement(ctx.LoopStatement().Statement())
	}
	var elseStmt Stmt
	if ctx.ElseStatement() != nil {
		elseStmt = b.buildStatement(ctx.ElseStatement().Statement())
	}
	return &SelectStmt{
		IsPreproc: ctx.HASH_SELECT() != nil,
		Var:       b.buildIdent(ctx.Ident()),
		Iter:      b.buildExpression(ctx.Expression()),
		Where:     b.buildCondExpr(ctx.ConditionExpression()),
		Body:      body,
		Else:      elseStmt,
		ScopeSpan: scopeSpan,
		NodeSpan:  fullSpan,
	}
}

func (b *builder) buildWhileLoopStatement(
	ctx dmlex.IWhileLoopStatementContext,
) *WhileStmt {
	if ctx == nil {
		return nil
	}
	var body Stmt
	if ctx.LoopStatement() != nil {
		body = b.buildStatement(ctx.LoopStatement().Statement())
	}
	return &WhileStmt{
		Cond:     b.buildCondExpr(ctx.ConditionExpression()),
		Body:     body,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildDoWhileLoopStatement(
	ctx dmlex.IDoWhileLoopStatementContext,
) *DoWhileStmt {
	if ctx == nil {
		return nil
	}
	var body Stmt
	if ctx.LoopStatement() != nil {
		body = b.buildStatement(ctx.LoopStatement().Statement())
	}
	return &DoWhileStmt{
		Body:     body,
		Cond:     b.buildCondExpr(ctx.ConditionExpression()),
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildTryStatement(ctx dmlex.ITryStatementContext) *TryStmt {
	if ctx == nil {
		return nil
	}
	var catchStmt Stmt
	if ctx.CatchStatement() != nil {
		catchStmt = b.buildStatement(ctx.CatchStatement().Statement())
	}
	return &TryStmt{
		Body:     b.buildStatement(ctx.Statement()),
		Catch:    catchStmt,
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildAfterStatement(
	ctx dmlex.IAfterStatementContext,
) *AfterStmt {
	if ctx == nil {
		return nil
	}
	sp := b.ruleSpan(ctx)
	a := &AfterStmt{
		UnitTokIdx: -1,
		ArrowSpan:  InvalidSpan,
		Call:       b.buildExpression(ctx.Expression()),
		ScopeSpan:  InvalidSpan,
		NodeSpan:   sp,
	}
	cond := ctx.AfterDelayCondition()
	if cond == nil {
		return a
	}
	a.Delay = b.buildExpression(cond.Expression())
	if cond.IDENTIFIER() != nil {
		if tok := cond.IDENTIFIER().GetSymbol(); tok != nil {
			a.Unit = tok.GetText()
			a.UnitSpan = b.tokSpan(tok)
			a.UnitTokIdx = b.mapTokIdx(tok)
		}
	}
	if cond.ARROW() != nil {
		a.HasArrow = true
		a.ArrowSpan = b.tokSpan(cond.ARROW().GetSymbol())
		a.ScopeSpan = Span{Start: a.ArrowSpan.Start, End: sp.End}
		if id := b.buildIdent(cond.Ident()); id != nil {
			a.HookArgs = append(a.HookArgs, id)
		}
		if cond.IdentList() != nil {
			a.HookArgs = append(
				a.HookArgs,
				b.buildIdentList(cond.IdentList())...)
		}
	}
	return a
}

func (b *builder) buildAssignStatement(
	ctx dmlex.IAssignStatementContext,
	sp Span,
) *AssignStmt {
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
		return &AssignStmt{
			LHS:      lhs,
			IsTuple:  true,
			RHS:      b.buildInitializer(ctx.Initializer()),
			NodeSpan: sp,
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
	return &AssignStmt{
		LHS:      lhs,
		RHS:      rhs,
		NodeSpan: sp,
	}
}

func (b *builder) buildAssignOpStmt(
	ctx dmlex.IAssignopContext,
	sp Span,
) *AssignOpStmt {
	if ctx == nil {
		return nil
	}
	op := TokenUnknown
	if ctx.GetOp() != nil {
		op = mapTokenKind(dmlex.GetTokenType(ctx.GetOp()))
	}
	return &AssignOpStmt{
		LHS:      b.buildExpression(ctx.Expression(0)),
		Op:       op,
		RHS:      b.buildExpression(ctx.Expression(1)),
		NodeSpan: sp,
	}
}

func (b *builder) buildReturnStatement(
	ctx dmlex.IReturnStatementContext,
) *ReturnStmt {
	if ctx == nil {
		return nil
	}
	return &ReturnStmt{
		Result:   b.buildInitializer(ctx.Initializer()),
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildGotoStatement(
	ctx dmlex.IGotoStatementContext,
) *GotoStmt {
	if ctx == nil {
		return nil
	}
	return &GotoStmt{
		Label:    b.buildIdent(ctx.Ident()),
		NodeSpan: b.ruleSpan(ctx),
	}
}

func (b *builder) buildLogStatement(
	ctx dmlex.ILogStatementContext,
) *LogStmt {
	if ctx == nil {
		return nil
	}
	l := &LogStmt{
		KindTokIdx: -1,
		KindSpan:   InvalidSpan,
		NodeSpan:   b.ruleSpan(ctx),
	}
	if lk := ctx.LogKind(); lk != nil {
		l.KindSpan = b.ruleSpan(lk)
		l.KindText = lk.GetText()
		if lk.IDENTIFIER() != nil {
			tok := lk.IDENTIFIER().GetSymbol()
			l.KindTokIdx = b.mapTokIdx(tok)
			l.KindIsIdent = true
		} else if lk.Utf8_sconst() != nil {
			l.KindIsString = true
		} else if tok := lk.GetStart(); tok != nil {
			l.KindTokIdx = b.mapTokIdx(tok)
		}
	}
	if ll := ctx.LogLevel(); ll != nil {
		l.Level = b.buildExpression(ll.Expression())
		if tl := ll.ThenLevel(); tl != nil {
			l.ThenLevel = b.buildExpression(tl.Expression())
		}
	}
	if lg := ctx.LogGroup(); lg != nil {
		l.Group = b.buildExpression(lg.Expression())
	}
	if lf := ctx.LogFormatString(); lf != nil {
		l.Format = b.buildBracketedStringLiteral(lf.Bracketed_string_literal())
	}
	if ctx.Expression_list_ntc_nonempty() != nil {
		l.Args = b.buildExpressionListNtc(ctx.Expression_list_ntc_nonempty())
	}
	return l
}
