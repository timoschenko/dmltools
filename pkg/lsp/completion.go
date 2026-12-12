// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

// Complete computes context-aware code completions at pos for uriStr.
func Complete(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	cfg *Config,
	pos protocol.Position,
) (*protocol.CompletionList, error) {
	return completeAt(
		ctx,
		fsCache,
		uriStr,
		workspaceRoot,
		cfg,
		pos,
		protocol.CompletionContext{
			TriggerKind: protocol.CompletionTriggerKindInvoked,
		},
	)
}

func emptyCompletionList() *protocol.CompletionList {
	return &protocol.CompletionList{
		IsIncomplete: false,
		Items:        []protocol.CompletionItem{},
	}
}

func completeAt(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
	workspaceRoot string,
	cfg *Config,
	pos protocol.Position,
	compCtx protocol.CompletionContext,
) (*protocol.CompletionList, error) {
	list, err := withNavContext(
		ctx,
		fsCache,
		uriStr,
		workspaceRoot,
		cfg,
		func(nc *navContext) (*protocol.CompletionList, error) {
			if err := nc.ctx.Err(); err != nil {
				return nil, err
			}
			cctx := classifyCompletionContext(
				nc.fsCache,
				nc.rootFile,
				pos,
				compCtx,
			)
			if cctx.kind == completionSuppress {
				return emptyCompletionList(), nil
			}
			if cctx.kind == completionImportPath {
				items := completeImportPaths(
					nc.fsCache,
					nc.rootFile,
					nc.workspaceRoot,
					nc.config,
					cctx,
				)
				sortCompletionItems(items)
				if items == nil {
					items = []protocol.CompletionItem{}
				}
				return &protocol.CompletionList{
					IsIncomplete: false,
					Items:        items,
				}, nil
			}

			r := completionResolver{
				nav:  nc,
				root: nc.rootFile,
				cctx: cctx,
				pos:  pos,
				col: newCompletionCollector(
					cctx.prefix,
					cctx.replaceRange,
				),
			}
			r.collect()
			items := r.col.build()
			return &protocol.CompletionList{
				IsIncomplete: false,
				Items:        items,
			}, nil
		},
	)
	if err != nil {
		return nil, err
	}
	if list == nil {
		return emptyCompletionList(), nil
	}
	return list, nil
}

type completionCollector struct {
	prefix       string
	replaceRange protocol.Range
	byLabel      map[string]int
	bestTier     map[string]int
	items        []protocol.CompletionItem
}

func newCompletionCollector(
	prefix string,
	replaceRange protocol.Range,
) *completionCollector {
	return &completionCollector{
		prefix:       prefix,
		replaceRange: replaceRange,
		byLabel:      make(map[string]int),
		bestTier:     make(map[string]int),
	}
}

func (c *completionCollector) has(label string) bool {
	_, ok := c.byLabel[label]
	return ok
}

func (c *completionCollector) addItem(
	label string,
	kind protocol.CompletionItemKind,
	detail string,
	doc string,
	tier int,
) {
	if label == "" {
		return
	}
	bucket, ok := matchCompletionPrefix(label, c.prefix)
	if !ok {
		return
	}

	if existingIdx, seen := c.byLabel[label]; seen {
		if tier >= c.bestTier[label] {
			// Enrich missing detail/doc from lower-priority inherited entry if needed.
			existing := &c.items[existingIdx]
			if existing.Detail.IsZero() && detail != "" {
				existing.Detail = protocol.NewOptional(detail)
			}
			if existing.Documentation == nil && doc != "" {
				existing.Documentation = &protocol.MarkupContent{
					Kind:  protocol.MarkupKindPlainText,
					Value: doc,
				}
			}
			return
		}
		c.bestTier[label] = tier
		c.items[existingIdx] = makeCompletionItem(
			label,
			kind,
			detail,
			doc,
			bucket,
			tier,
			c.replaceRange,
		)
		return
	}

	c.byLabel[label] = len(c.items)
	c.bestTier[label] = tier
	c.items = append(c.items, makeCompletionItem(
		label,
		kind,
		detail,
		doc,
		bucket,
		tier,
		c.replaceRange,
	))
}

func (c *completionCollector) addSymbol(sym *Symbol, tier int) {
	if sym == nil || sym.Name == "" {
		return
	}
	c.addItem(
		sym.Name,
		completionKindForSymbol(sym),
		sym.Detail,
		sym.Doc,
		tier,
	)
}

func (c *completionCollector) addKeywords(
	words []string,
	kind protocol.CompletionItemKind,
	detail string,
	tier int,
) {
	for _, w := range words {
		c.addItem(w, kind, detail, "", tier)
	}
}

func (c *completionCollector) build() []protocol.CompletionItem {
	if len(c.items) == 0 {
		return []protocol.CompletionItem{}
	}
	sortCompletionItems(c.items)
	return c.items
}

func makeCompletionItem(
	label string,
	kind protocol.CompletionItemKind,
	detail string,
	doc string,
	bucket int,
	tier int,
	replaceRange protocol.Range,
) protocol.CompletionItem {
	item := protocol.CompletionItem{
		Label: label,
		Kind:  kind,
		SortText: protocol.NewOptional(
			fmt.Sprintf("%d_%d_%s", bucket, tier, strings.ToLower(label)),
		),
		InsertTextFormat: protocol.InsertTextFormatPlainText,
		TextEdit: &protocol.TextEdit{
			Range:   replaceRange,
			NewText: label,
		},
	}
	if detail != "" {
		item.Detail = protocol.NewOptional(detail)
	}
	if doc != "" {
		item.Documentation = &protocol.MarkupContent{
			Kind:  protocol.MarkupKindPlainText,
			Value: doc,
		}
	}
	return item
}

func sortCompletionItems(items []protocol.CompletionItem) {
	slices.SortFunc(items, func(a, b protocol.CompletionItem) int {
		sa, _ := a.SortText.Get()
		sb, _ := b.SortText.Get()
		return cmp.Or(
			cmp.Compare(sa, sb),
			cmp.Compare(a.Label, b.Label),
		)
	})
}

func matchCompletionPrefix(label, prefix string) (int, bool) {
	if prefix == "" {
		return 0, true
	}
	if strings.HasPrefix(label, prefix) {
		return 0, true
	}
	lowerLabel := strings.ToLower(label)
	lowerPrefix := strings.ToLower(prefix)
	if strings.HasPrefix(lowerLabel, lowerPrefix) {
		return 1, true
	}
	if isSubsequenceMatch(lowerLabel, lowerPrefix) {
		return 2, true
	}
	return 0, false
}

func isSubsequenceMatch(haystack, needle string) bool {
	if needle == "" {
		return true
	}
	nr := []rune(needle)
	ni := 0
	for _, r := range haystack {
		if unicode.ToLower(r) == nr[ni] {
			ni++
			if ni == len(nr) {
				return true
			}
		}
	}
	return false
}

func completionKindForSymbol(sym *Symbol) protocol.CompletionItemKind {
	if sym == nil {
		return protocol.CompletionItemKindText
	}
	switch sym.Kind {
	case SymbolKindTemplate:
		return protocol.CompletionItemKindInterface
	case SymbolKindMethod:
		return protocol.CompletionItemKindMethod
	case SymbolKindParam:
		return protocol.CompletionItemKindProperty
	case SymbolKindConstant:
		return protocol.CompletionItemKindConstant
	case SymbolKindTypedef:
		return protocol.CompletionItemKindTypeParameter
	case SymbolKindObject:
		return protocol.CompletionItemKindClass
	case SymbolKindVariable, SymbolKindSession, SymbolKindSaved,
		SymbolKindParameter:
		if sym.IsFunc {
			return protocol.CompletionItemKindFunction
		}
		return protocol.CompletionItemKindVariable
	case SymbolKindHook:
		return protocol.CompletionItemKindEvent
	case SymbolKindExtern:
		if sym.IsFunc {
			return protocol.CompletionItemKindFunction
		}
		return protocol.CompletionItemKindVariable
	case SymbolKindLogGroup:
		return protocol.CompletionItemKindEnumMember
	case SymbolKindStruct:
		return protocol.CompletionItemKindStruct
	case SymbolKindField:
		return protocol.CompletionItemKindField
	default:
		return protocol.CompletionItemKindText
	}
}

type completionResolver struct {
	nav  *navContext
	root *workspaceFile
	cctx completionContext
	pos  protocol.Position
	col  *completionCollector
}

func (r *completionResolver) collect() {
	switch r.cctx.kind {
	case completionMember:
		r.completeMembers()
	case completionDesignatedField:
		r.completeDesignatedFields()
	case completionTemplate:
		r.completeTemplates()
	case completionOverride:
		r.completeOverrides()
	case completionImplement:
		r.completeImplement()
	case completionLogKind:
		r.col.addKeywords(
			logKindKeywords,
			protocol.CompletionItemKindKeyword,
			"log kind",
			0,
		)
	case completionLogGroup:
		r.completeLogGroup()
	case completionBitorder:
		r.col.addKeywords(
			bitorderKeywords,
			protocol.CompletionItemKindKeyword,
			"bitorder",
			0,
		)
	case completionVersion:
		r.col.addItem(
			dmlast.SupportedDmlVersion,
			protocol.CompletionItemKindConstant,
			"DML version",
			"",
			0,
		)
	case completionProvisional:
		r.col.addKeywords(
			provisionalFeatures,
			protocol.CompletionItemKindKeyword,
			"provisional feature",
			0,
		)
	case completionStructTag:
		r.completeStructTags()
	case completionType:
		r.completeTypes()
	case completionObjectHeader:
		r.col.addKeywords(
			objectHeaderKeywords,
			protocol.CompletionItemKindKeyword,
			"keyword",
			3,
		)
	case completionIsOnly:
		r.col.addKeywords(
			isOnlyKeywords,
			protocol.CompletionItemKindKeyword,
			"keyword",
			3,
		)
	case completionInDirective:
		r.col.addKeywords(
			inDirectiveKeywords,
			protocol.CompletionItemKindKeyword,
			"keyword",
			3,
		)
	case completionMethodHeader:
		r.col.addKeywords(
			methodHeaderKeywords,
			protocol.CompletionItemKindKeyword,
			"keyword",
			3,
		)
	case completionParamHeader:
		r.col.addKeywords(
			paramHeaderKeywords,
			protocol.CompletionItemKindKeyword,
			"keyword",
			3,
		)
	case completionTopLevelDecl:
		r.col.addKeywords(
			topLevelKeywords,
			protocol.CompletionItemKindKeyword,
			"keyword",
			3,
		)
	case completionObjectDecl:
		r.col.addKeywords(
			objectBodyKeywords,
			protocol.CompletionItemKindKeyword,
			"keyword",
			3,
		)
	case completionStmt:
		r.completeScopedSymbols(true)
		r.col.addKeywords(
			stmtKeywords,
			protocol.CompletionItemKindKeyword,
			"keyword",
			3,
		)
		r.col.addKeywords(
			exprKeywords,
			protocol.CompletionItemKindKeyword,
			"keyword",
			3,
		)
	case completionExpr:
		r.completeScopedSymbols(true)
		r.col.addKeywords(
			exprKeywords,
			protocol.CompletionItemKindKeyword,
			"keyword",
			3,
		)
	}
}

func (r *completionResolver) completeMembers() {
	visited := make(map[symbolKey]struct{})
	expr := r.nav.expr()

	var val resolvedValue
	switch {
	case r.cctx.memberExpr != nil:
		val = expr.resolveExpr(
			r.cctx.memberExpr,
			r.cctx.scope,
			r.root,
			visited,
		)
	case len(r.cctx.memberFallbackSteps) > 0:
		val = r.resolveMemberSteps(r.cctx.memberFallbackSteps, visited)
	}
	if val.Symbol == nil && val.TypeExpr == nil {
		return
	}
	r.collectMembersOfValue(val, visited)
}

func (r *completionResolver) resolveMemberSteps(
	steps []memberStep,
	visited map[symbolKey]struct{},
) resolvedValue {
	if len(steps) == 0 {
		return resolvedValue{}
	}
	expr := r.nav.expr()
	inh := r.nav.inheritance()

	var val resolvedValue
	first := steps[0]
	switch {
	case first.castType != "":
		if sym, f := expr.lookupTypeOrTemplateByName(
			first.castType,
			r.cctx.scope,
			r.root,
		); sym != nil {
			val = expr.resolvedValueForSymbol(sym, f, visited)
		}
	case first.name == "default":
		if sym, f := inh.resolveDefaultTarget(
			r.cctx.scope,
			r.root,
		); sym != nil {
			val = expr.resolvedValueForSymbol(sym, f, visited)
		}
	default:
		if sym, f := r.nav.resolveBaseIdent(
			first.name,
			r.cctx.scope,
			r.root,
		); sym != nil {
			val = expr.resolvedValueForSymbol(sym, f, visited)
		}
	}
	if val.Symbol == nil && val.TypeExpr == nil {
		return resolvedValue{}
	}
	val = applyStepPostfixes(val, first)

	for _, step := range steps[1:] {
		val = expr.lookupMemberOnValue(val, step.name, visited)
		if val.Symbol == nil && val.TypeExpr == nil {
			return resolvedValue{}
		}
		val = applyStepPostfixes(val, step)
	}
	return val
}

func applyStepPostfixes(val resolvedValue, step memberStep) resolvedValue {
	if step.called {
		if val.Symbol != nil && val.Symbol.Kind == SymbolKindMethod {
			val = resolvedValue{
				OwnerFile: val.OwnerFile,
				TypeExpr:  val.Symbol.TypeExpr,
				TypeScope: val.Symbol.DefScope,
				TypeFile:  val.OwnerFile,
			}
		} else {
			ftExpr := val.TypeExpr
			if ftExpr == nil && val.Symbol != nil && val.Symbol.IsFunc {
				ftExpr = val.Symbol.TypeExpr
			}
			if ft := unwrapCallTargetFuncType(ftExpr); ft != nil {
				val = resolvedValue{
					OwnerFile: val.OwnerFile,
					TypeExpr:  ft.Elem(),
					TypeScope: val.TypeScope,
					TypeFile:  val.TypeFile,
				}
			} else {
				return resolvedValue{}
			}
		}
	}
	if step.indexed {
		if val.Symbol != nil && (val.Symbol.Kind == SymbolKindObject ||
			val.Symbol.Kind == SymbolKindTemplate) {
			return val
		}
		if val.TypeExpr != nil {
			val.Symbol = nil
			val.TypeExpr = unwrapOneIndexLayer(val.TypeExpr)
		}
	}
	return val
}

func (r *completionResolver) collectMembersOfValue(
	val resolvedValue,
	visited map[symbolKey]struct{},
) {
	if val.Symbol != nil {
		sym := val.Symbol
		ownerFile := val.OwnerFile
		if sym.Kind == SymbolKindObject || sym.Kind == SymbolKindTemplate {
			r.collectContainerMembers(sym, ownerFile)
		}
		if sym.EachTemplate != "" {
			if tSym, tFile := r.nav.lookupTemplate(
				sym.EachTemplate,
				ownerFile,
			); tSym != nil {
				r.collectContainerMembers(tSym, tFile)
			}
		}
	}

	expr := r.nav.expr()
	typeExpr := val.TypeExpr
	typeScope := val.TypeScope
	typeFile := val.TypeFile
	if val.Symbol != nil {
		if typeExpr == nil {
			typeExpr, typeScope, typeFile = expr.resolveEffectiveType(
				val.Symbol,
				val.OwnerFile,
				visited,
			)
		}
		if typeScope == nil {
			typeScope = val.Symbol.DefScope
		}
	}
	if typeFile == nil {
		typeFile = val.OwnerFile
	}
	if typeExpr == nil {
		return
	}

	typeSym, resolvedFile, resolvedType := expr.resolveTypeToSymbol(
		typeExpr,
		typeScope,
		typeFile,
		visited,
		true,
	)
	if typeSym != nil &&
		(typeSym.Kind == SymbolKindObject ||
			typeSym.Kind == SymbolKindTemplate) {
		r.collectContainerMembers(typeSym, resolvedFile)
	}
	r.collectCompositeFields(typeSym, resolvedFile, resolvedType, nil)
}

func (r *completionResolver) collectContainerMembers(
	sym *Symbol,
	ownerFile *workspaceFile,
) {
	if sym == nil {
		return
	}
	inh := r.nav.inheritance()
	addDirect := func(container *Symbol, tier int) {
		if container == nil {
			return
		}
		for _, child := range container.Children {
			r.addContainerMember(child, tier)
		}
		if container.Scope != nil {
			for _, child := range container.Scope.Symbols {
				r.addContainerMember(child, tier)
			}
		}
	}

	addDirect(sym, 0)
	inh.walkInheritedContainers(
		sym,
		ownerFile,
		walkOnce,
		func(container *Symbol, _ *workspaceFile, _ int) bool {
			addDirect(container, 1)
			return true
		},
	)

	if sym.IsDevice && ownerFile != nil {
		for _, f := range r.nav.unitFilesFor(ownerFile) {
			if f == nil || f.Symbols == nil ||
				f.Symbols.GlobalScope == nil {
				continue
			}
			for _, g := range f.Symbols.GlobalScope.Symbols {
				if g != nil && !g.IsDevice && isDeviceMemberKind(g.Kind) {
					r.addContainerMember(g, 1)
				}
			}
		}
	}

	if sym.Kind == SymbolKindObject && !sym.IsDevice && !sym.IsInEach {
		if parentSym, _ := r.nav.resolveParentOfObject(
			sym,
			ownerFile,
		); parentSym != nil {
			detail := "parent"
			if parentSym.Name != "" {
				if parentSym.Detail != "" {
					detail = parentSym.Detail + " " + parentSym.Name
				} else {
					detail = parentSym.Name
				}
			}
			r.col.addItem(
				"parent",
				protocol.CompletionItemKindVariable,
				detail,
				parentSym.Doc,
				1,
			)
		}
	}
}

func (r *completionResolver) addContainerMember(sym *Symbol, tier int) {
	if sym == nil || sym.Name == "" || sym.IsInEach || sym.IsDevice {
		return
	}
	if sym.Kind == SymbolKindTemplate || sym.Kind == SymbolKindParameter {
		return
	}
	detail := sym.Detail
	if sym.Kind == SymbolKindParam && detail == "param" {
		if te, _, _ := r.nav.expr().resolveEffectiveType(
			sym,
			r.nav.fileForSymbol(sym, r.root),
			make(map[symbolKey]struct{}),
		); te != nil {
			if ft := dmlast.FormatFieldType(te); ft != "" {
				detail = "param : " + ft
			}
		}
	}
	r.col.addItem(
		sym.Name,
		completionKindForSymbol(sym),
		detail,
		sym.Doc,
		tier,
	)
}

func (r *completionResolver) collectCompositeFields(
	typeSym *Symbol,
	typeFile *workspaceFile,
	resolvedType dmlast.TypeExpr,
	exclude map[string]struct{},
) {
	if !dmlast.IsCompositeType(resolvedType) && typeSym != nil &&
		typeSym.TypeExpr != nil {
		resolvedType = typeSym.TypeExpr
	}
	members := dmlast.CompositeMembers(resolvedType)
	if len(members) == 0 && typeSym != nil && len(typeSym.Children) > 0 {
		for _, child := range typeSym.Children {
			if child == nil || child.Kind != SymbolKindField {
				continue
			}
			if _, skip := exclude[child.Name]; skip {
				continue
			}
			r.col.addSymbol(child, 0)
		}
		return
	}
	for _, fv := range members {
		if fv == nil {
			continue
		}
		name, ok := validIdentName(fv.Name())
		if !ok {
			continue
		}
		if _, skip := exclude[name]; skip {
			continue
		}
		if typeFile != nil && typeFile.AST != nil && typeFile.Symbols != nil {
			nr := toProtoRange(typeFile.AST.Source(), fv.Name().Span())
			if indexed, exists := typeFile.Symbols.ByNameRange[nr]; exists &&
				indexed != nil {
				r.col.addSymbol(indexed, 0)
				continue
			}
		}
		if typeSym != nil && typeSym.Children != nil {
			if child, exists := typeSym.Children[name]; exists && child != nil {
				r.col.addSymbol(child, 0)
				continue
			}
		}
		r.col.addItem(
			name,
			protocol.CompletionItemKindField,
			formatFieldVarType(fv),
			"",
			0,
		)
	}
}

func (r *completionResolver) completeDesignatedFields() {
	visited := make(map[symbolKey]struct{})
	expr := r.nav.expr()

	var val resolvedValue
	var ok bool
	if r.cctx.designatedCur.Valid() {
		val, ok = r.resolveDesignatedTargetFromCursor(
			r.cctx.designatedCur,
			visited,
		)
	}
	if !ok {
		val = r.resolveDesignatedTargetFromTokens(
			r.cctx.designatedBaseToks,
			visited,
		)
	}

	typeExpr := val.TypeExpr
	typeScope := val.TypeScope
	typeFile := val.TypeFile
	if val.Symbol != nil && typeExpr == nil {
		typeExpr, typeScope, typeFile = expr.resolveEffectiveType(
			val.Symbol,
			val.OwnerFile,
			visited,
		)
	}
	if typeFile == nil {
		typeFile = val.OwnerFile
	}
	if typeExpr == nil {
		return
	}
	typeSym, resolvedFile, resolvedType := expr.resolveTypeToSymbol(
		typeExpr,
		typeScope,
		typeFile,
		visited,
		true,
	)
	r.collectCompositeFields(
		typeSym,
		resolvedFile,
		resolvedType,
		r.cctx.existingFields,
	)
}

func (r *completionResolver) resolveDesignatedTargetFromCursor(
	cur dmlast.Cursor,
	visited map[symbolKey]struct{},
) (resolvedValue, bool) {
	var fieldPath []string
	var rootType dmlast.TypeExpr
	var rootExpr dmlast.Expr

	walkCur := cur
	for walkCur.Valid() {
		pCur, ok := walkCur.Parent()
		if !ok {
			break
		}
		switch p := pCur.Node().(type) {
		case dmlast.CompoundLit:
			walkCur = pCur
		case dmlast.DesignatedInit:
			if p.Field() != nil && p.Field().Name() != "" {
				fieldPath = append(fieldPath, p.Field().Name())
			}
			walkCur = pCur
		case dmlast.CastExpr:
			rootType = p.Type()
			goto foundRoot
		case dmlast.VarDecl:
			if vars := p.Vars(); len(vars) > 0 && vars[0] != nil {
				rootType = vars[0].Type()
			}
			goto foundRoot
		case dmlast.ParamDecl:
			rootType = p.Type()
			goto foundRoot
		case dmlast.AssignStmt:
			if lhs := p.LHS(); len(lhs) > 0 {
				rootExpr = lhs[0]
			}
			goto foundRoot
		default:
			return resolvedValue{}, false
		}
	}

foundRoot:
	expr := r.nav.expr()
	var val resolvedValue
	switch {
	case rootType != nil:
		val = resolvedValue{
			OwnerFile: r.root,
			TypeExpr:  rootType,
			TypeScope: r.cctx.scope,
			TypeFile:  r.root,
		}
	case rootExpr != nil:
		val = expr.resolveExpr(rootExpr, r.cctx.scope, r.root, visited)
	default:
		return resolvedValue{}, false
	}

	for _, seg := range slices.Backward(fieldPath) {
		val = expr.lookupMemberOnValue(val, seg, visited)
		if val.Symbol == nil && val.TypeExpr == nil {
			return resolvedValue{}, false
		}
	}
	return val, true
}

func (r *completionResolver) resolveDesignatedTargetFromTokens(
	beforeDot []dmlast.Token,
	visited map[symbolKey]struct{},
) resolvedValue {
	var nestedFields []string
	toks := beforeDot

	for len(toks) > 0 {
		depth := 0
		openIdx := -1
		for i, tok := range slices.Backward(toks) {
			switch tok.Kind() {
			case dmlast.TokenRbrace:
				depth++
			case dmlast.TokenLbrace:
				if depth == 0 {
					openIdx = i
					goto foundBrace
				}
				depth--
			}
		}
	foundBrace:
		if openIdx <= 0 {
			return resolvedValue{}
		}
		pre := toks[:openIdx]
		lastPre := pre[len(pre)-1].Kind()
		if lastPre == dmlast.TokenLparen && len(pre) >= 2 &&
			pre[len(pre)-2].Kind() == dmlast.TokenCast {
			typeName := r.extractCastTargetAfterBrace(toks[openIdx])
			if typeName == "" {
				return resolvedValue{}
			}
			var val resolvedValue
			if sym, f := r.nav.expr().lookupTypeOrTemplateByName(
				typeName,
				r.cctx.scope,
				r.root,
			); sym != nil {
				val = r.nav.expr().resolvedValueForSymbol(sym, f, visited)
			}
			for _, seg := range slices.Backward(nestedFields) {
				val = r.nav.expr().lookupMemberOnValue(val, seg, visited)
			}
			return val
		}
		if lastPre != dmlast.TokenAssign && lastPre != dmlast.TokenNewAssign {
			return resolvedValue{}
		}
		// Check for nested `.field = {`
		if len(pre) >= 3 && pre[len(pre)-3].Kind() == dmlast.TokenDot {
			nestedFields = append(nestedFields, pre[len(pre)-2].Text())
			toks = pre[:len(pre)-3]
			continue
		}

		// Top-level LHS before `=` or `:=` in the statement.
		clauseStart := lastClauseStart(pre[:len(pre)-1])
		lhs := pre[clauseStart : len(pre)-1]
		if len(lhs) == 0 {
			return resolvedValue{}
		}

		var val resolvedValue
		switch lhs[0].Kind() {
		case dmlast.TokenLocal,
			dmlast.TokenSession,
			dmlast.TokenSaved,
			dmlast.TokenStatic:
			// `local [const] [struct] TypeName varName`
			typeName := findTypeNameInDeclTokens(lhs[1 : len(lhs)-1])
			if typeName != "" {
				if sym, f := r.nav.expr().lookupTypeOrTemplateByName(
					typeName,
					r.cctx.scope,
					r.root,
				); sym != nil {
					val = r.nav.expr().resolvedValueForSymbol(sym, f, visited)
				}
			}
		case dmlast.TokenParam:
			// `param p : [struct] TypeName`
			for i, t := range lhs {
				if t.Kind() == dmlast.TokenColon && i+1 < len(lhs) {
					typeName := findTypeNameInDeclTokens(lhs[i+1:])
					if typeName != "" {
						if sym, f := r.nav.expr().lookupTypeOrTemplateByName(
							typeName,
							r.cctx.scope,
							r.root,
						); sym != nil {
							val = r.nav.expr().resolvedValueForSymbol(
								sym,
								f,
								visited,
							)
						}
					}
					break
				}
			}
		default:
			if steps := extractMemberStepsFromTokens(lhs); len(steps) > 0 {
				val = r.resolveMemberSteps(steps, visited)
			}
		}

		for _, seg := range slices.Backward(nestedFields) {
			val = r.nav.expr().lookupMemberOnValue(val, seg, visited)
		}
		return val
	}
	return resolvedValue{}
}

func (r *completionResolver) extractCastTargetAfterBrace(
	openBrace dmlast.Token,
) string {
	if r.root == nil || r.root.AST == nil || !openBrace.Span().IsValid() {
		return ""
	}
	var after []dmlast.Token
	for _, tok := range r.root.AST.Tokens() {
		if tok.Kind() <= dmlast.TokenEOF ||
			tok.Channel() != dmlast.ChannelDefault {
			continue
		}
		if tok.Span().Start() < openBrace.Span().Start() {
			continue
		}
		after = append(after, tok)
	}
	bDepth := 0
	closeBraceIdx := -1
	for i, tok := range after {
		switch tok.Kind() {
		case dmlast.TokenLbrace:
			bDepth++
		case dmlast.TokenRbrace:
			bDepth--
			if bDepth == 0 {
				closeBraceIdx = i
				goto foundClose
			}
		}
	}
foundClose:
	if closeBraceIdx < 0 || closeBraceIdx+2 >= len(after) ||
		after[closeBraceIdx+1].Kind() != dmlast.TokenComma {
		return ""
	}
	pDepth := 0
	var typeToks []dmlast.Token
	for _, tok := range after[closeBraceIdx+2:] {
		switch tok.Kind() {
		case dmlast.TokenLparen:
			pDepth++
		case dmlast.TokenRparen:
			if pDepth == 0 {
				return findTypeNameInDeclTokens(typeToks)
			}
			pDepth--
		}
		typeToks = append(typeToks, tok)
	}
	return findTypeNameInDeclTokens(typeToks)
}

func findTypeNameInDeclTokens(toks []dmlast.Token) string {
	for _, tok := range slices.Backward(toks) {
		if tok.Kind() == dmlast.TokenIdentifier {
			return tok.Text()
		}
	}
	return ""
}

func (r *completionResolver) completeTemplates() {
	for idx, f := range r.nav.unitFilesFor(r.root) {
		if f == nil || f.Symbols == nil {
			continue
		}
		tier := 1
		if idx == 0 {
			tier = 0
		}
		for _, tSym := range f.Symbols.Templates {
			if tSym == nil || tSym.Name == "" {
				continue
			}
			if tSym.Name == r.cctx.selfTemplateName {
				continue
			}
			if _, dup := r.cctx.existingTemplates[tSym.Name]; dup {
				continue
			}
			r.col.addSymbol(tSym, tier)
		}
	}
}

func (r *completionResolver) containerScopeAndSymbol() (
	*Symbol,
	*workspaceFile,
) {
	for sc := r.cctx.scope; sc != nil; sc = sc.Parent {
		if sc.Kind == ScopeObject && sc.Owner != nil {
			return sc.Owner, r.nav.fileForSymbol(sc.Owner, r.root)
		}
	}
	if r.cctx.enclosingObj != nil {
		return r.cctx.enclosingObj, r.nav.fileForSymbol(
			r.cctx.enclosingObj,
			r.root,
		)
	}
	return r.root.Symbols.DeviceOrGlobalSymbol(), r.root
}

func (r *completionResolver) completeOverrides() {
	container, containerFile := r.containerScopeAndSymbol()
	if container == nil {
		return
	}
	inh := r.nav.inheritance()
	visited := make(map[symbolKey]struct{})

	switch r.cctx.overrideKind {
	case overrideParam:
		directDefs := make(map[string]struct{})
		for _, mem := range container.Children {
			if mem != nil && mem.Kind == SymbolKindParam && mem.IsDefinition {
				directDefs[mem.Name] = struct{}{}
			}
		}
		inh.walkInheritedContainers(
			container,
			containerFile,
			walkOnce,
			func(inhCont *Symbol, inhFile *workspaceFile, _ int) bool {
				for _, mem := range inhCont.Children {
					if mem == nil || mem.Kind != SymbolKindParam ||
						mem.Name == "" {
						continue
					}
					if _, defined := directDefs[mem.Name]; defined {
						continue
					}
					detail := mem.Detail
					if detail == "param" {
						if te, _, _ := r.nav.expr().resolveEffectiveType(
							mem,
							inhFile,
							visited,
						); te != nil {
							if ft := dmlast.FormatFieldType(te); ft != "" {
								detail = "param : " + ft
							}
						}
					}
					if inhCont.Name != "" {
						detail = detail + " (from " + inhCont.Name + ")"
					}
					r.col.addItem(
						mem.Name,
						protocol.CompletionItemKindProperty,
						detail,
						mem.Doc,
						0,
					)
				}
				return true
			},
		)

	case overrideMethod:
		directDefs := make(map[string]struct{})
		for _, mem := range container.Children {
			if mem != nil && mem.Kind == SymbolKindMethod && mem.IsDefinition {
				directDefs[mem.Name] = struct{}{}
			}
		}
		inh.walkInheritedContainers(
			container,
			containerFile,
			walkOnce,
			func(inhCont *Symbol, _ *workspaceFile, _ int) bool {
				for _, mem := range inhCont.Children {
					if mem == nil || mem.Kind != SymbolKindMethod ||
						mem.Name == "" {
						continue
					}
					if _, defined := directDefs[mem.Name]; defined {
						continue
					}
					detail := mem.Detail
					if inhCont.Name != "" {
						detail = detail + " (from " + inhCont.Name + ")"
					}
					r.col.addItem(
						mem.Name,
						protocol.CompletionItemKindMethod,
						detail,
						mem.Doc,
						0,
					)
				}
				return true
			},
		)

	case overrideObject:
		inh.walkInheritedContainers(
			container,
			containerFile,
			walkOnce,
			func(inhCont *Symbol, _ *workspaceFile, _ int) bool {
				for _, mem := range inhCont.Children {
					if mem == nil || mem.Kind != SymbolKindObject ||
						mem.ObjectKind != r.cctx.overrideObjKind ||
						mem.Name == "" {
						continue
					}
					r.col.addSymbol(mem, 0)
				}
				return true
			},
		)
		if r.cctx.isInObjectExt {
			// `in <objKind> <name>` can also extend objects of matching kind
			// declared in the same parent scope across the compilation unit.
			for _, f := range r.nav.unitFilesFor(r.root) {
				if f == nil || f.Symbols == nil {
					continue
				}
				for _, obj := range f.Symbols.Objects {
					if obj == nil || obj.IsDevice || obj.IsInEach ||
						obj.Name == "" ||
						obj.ObjectKind != r.cctx.overrideObjKind {
						continue
					}
					if sameEnclosingObjectPath(container, obj.Parent) {
						r.col.addSymbol(obj, 1)
					}
				}
			}
		}
	}
}

func sameEnclosingObjectPath(container, targetParent *Symbol) bool {
	if container == nil || container.IsDevice {
		return targetParent == nil || targetParent.IsDevice
	}
	if targetParent == nil {
		return false
	}
	return container.Name == targetParent.Name &&
		container.ObjectKind == targetParent.ObjectKind
}

func (r *completionResolver) completeImplement() {
	for idx, f := range r.nav.unitFilesFor(r.root) {
		if f == nil || f.Symbols == nil {
			continue
		}
		tier := 1
		if idx == 0 {
			tier = 0
		}
		for _, obj := range f.Symbols.Objects {
			if obj == nil || obj.Name == "" {
				continue
			}
			if obj.ObjectKind == dmlast.ObjectInterface {
				r.col.addSymbol(obj, tier)
			}
		}
	}
}

func (r *completionResolver) completeLogGroup() {
	for idx, f := range r.nav.unitFilesFor(r.root) {
		if f == nil || f.Symbols == nil || f.Symbols.GlobalScope == nil {
			continue
		}
		tier := 1
		if idx == 0 {
			tier = 0
		}
		for _, sym := range f.Symbols.GlobalScope.Symbols {
			if sym != nil && sym.Kind == SymbolKindLogGroup {
				r.col.addSymbol(sym, tier)
			}
		}
	}
	r.completeScopedSymbols(false)
}

func (r *completionResolver) completeStructTags() {
	wantStruct := r.cctx.structTagKind == "struct"
	matchesTagKind := func(sym *Symbol) bool {
		if sym == nil || sym.Kind != SymbolKindStruct || sym.Name == "" {
			return false
		}
		if strings.HasPrefix(sym.Detail, "typedef ") ||
			strings.HasPrefix(sym.Detail, "extern typedef") {
			return false
		}
		base := unwrapTypeWrappers(sym.TypeExpr)
		if tt, ok := base.(dmlast.TaggedType); ok {
			if tt.Tag() == nil || tt.Tag().Name() != sym.Name {
				return false
			}
		}
		switch base.(type) {
		case dmlast.StructType:
			return wantStruct
		case dmlast.UnionType:
			return !wantStruct
		}
		if wantStruct {
			return strings.HasPrefix(sym.Detail, "struct")
		}
		return strings.HasPrefix(sym.Detail, "union")
	}

	for sc := r.cctx.scope; sc != nil; sc = sc.Parent {
		for _, sym := range sc.Symbols {
			if matchesTagKind(sym) {
				r.col.addSymbol(sym, 0)
			}
		}
	}
	for idx, f := range r.nav.unitFilesFor(r.root) {
		if f == nil || f.Symbols == nil || f.Symbols.GlobalScope == nil {
			continue
		}
		tier := 2
		if idx == 0 {
			tier = 1
		}
		for _, sym := range f.Symbols.GlobalScope.Symbols {
			if matchesTagKind(sym) {
				r.col.addSymbol(sym, tier)
			}
		}
	}
}

func (r *completionResolver) completeTypes() {
	isTypeSym := func(sym *Symbol) bool {
		if sym == nil || sym.Name == "" {
			return false
		}
		return sym.Kind == SymbolKindTypedef || sym.Kind == SymbolKindStruct
	}

	for sc := r.cctx.scope; sc != nil; sc = sc.Parent {
		tier := 0
		if sc.Kind == ScopeGlobal {
			tier = 1
		}
		for _, sym := range sc.Symbols {
			if isTypeSym(sym) {
				r.col.addSymbol(sym, tier)
			}
		}
	}

	for idx, f := range r.nav.unitFilesFor(r.root) {
		if f == nil || f.Symbols == nil || f.Symbols.GlobalScope == nil {
			continue
		}
		tier := 2
		if idx == 0 {
			tier = 1
		}
		for _, sym := range f.Symbols.GlobalScope.Symbols {
			if isTypeSym(sym) {
				r.col.addSymbol(sym, tier)
			}
		}
	}

	r.col.addKeywords(
		builtinPrimitiveTypes,
		protocol.CompletionItemKindKeyword,
		"built-in type",
		3,
	)
	if r.cctx.prefix != "" && dmlast.IsBuiltinTypeName(r.cctx.prefix) &&
		!r.col.has(r.cctx.prefix) {
		r.col.addItem(
			r.cctx.prefix,
			protocol.CompletionItemKindKeyword,
			"built-in type",
			"",
			3,
		)
	}
	r.col.addKeywords(
		typeKeywords,
		protocol.CompletionItemKindKeyword,
		"keyword",
		3,
	)
}

func (r *completionResolver) completeScopedSymbols(includeSpecial bool) {
	// Tier 0: Method/block lexical scopes (innermost outward).
	for sc := r.cctx.scope; sc != nil &&
		(sc.Kind == ScopeBlock || sc.Kind == ScopeMethod); sc = sc.Parent {
		for _, decls := range sc.Decls {
			var chosen *Symbol
			for _, sym := range decls {
				if sym == nil || sym.Name == "" {
					continue
				}
				if (sym.Kind == SymbolKindVariable ||
					sym.Kind == SymbolKindSession ||
					sym.Kind == SymbolKindSaved) &&
					sym.NameRange != (protocol.Range{}) {
					if !positionLess(sym.NameRange.Start, r.pos) ||
						rangeContains(sym.FullRange, r.pos) {
						continue
					}
				}
				chosen = sym
			}
			if chosen != nil {
				r.col.addSymbol(chosen, 0)
			}
		}
	}

	// Tier 1: Special keywords & enclosing object hierarchy members.
	if includeSpecial {
		r.addSpecialHierarchyItems()
	}

	for sc := r.cctx.scope; sc != nil; sc = sc.Parent {
		if sc.Kind != ScopeObject || sc.Owner == nil {
			continue
		}
		ownerFile := r.nav.fileForSymbol(sc.Owner, r.root)
		for _, mem := range sc.Symbols {
			r.addContainerMember(mem, 1)
		}
		for _, mem := range sc.Owner.Children {
			r.addContainerMember(mem, 1)
		}
		r.nav.inheritance().walkInheritedContainers(
			sc.Owner,
			ownerFile,
			walkOnce,
			func(inhCont *Symbol, _ *workspaceFile, _ int) bool {
				for _, mem := range inhCont.Children {
					r.addContainerMember(mem, 1)
				}
				return true
			},
		)
	}

	// Tier 2: Device-level members, compilation-unit globals, and -D defines.
	devSym, devFile := r.nav.resolveDeviceSymbol(r.root)
	if devSym != nil {
		for _, mem := range devSym.Children {
			r.addContainerMember(mem, 2)
		}
		r.nav.inheritance().walkInheritedContainers(
			devSym,
			devFile,
			walkOnce,
			func(inhCont *Symbol, _ *workspaceFile, _ int) bool {
				for _, mem := range inhCont.Children {
					r.addContainerMember(mem, 2)
				}
				return true
			},
		)
	}

	for _, f := range r.nav.unitFilesFor(r.root) {
		if f == nil || f.Symbols == nil || f.Symbols.GlobalScope == nil {
			continue
		}
		for _, sym := range f.Symbols.GlobalScope.Symbols {
			if sym == nil || sym.Name == "" || sym.IsDevice {
				continue
			}
			switch sym.Kind {
			case SymbolKindTemplate, SymbolKindStruct, SymbolKindTypedef:
				continue
			}
			r.col.addSymbol(sym, 2)
		}
	}

	if r.nav.config != nil {
		for name, val := range r.nav.config.DefinesForFile(
			r.root.CanonPath,
			r.nav.workspaceRoot,
		) {
			if r.col.has(name) {
				continue
			}
			detail := "define (-D)"
			if raw := val.DMLLiteral(); raw != "" {
				detail = "define (-D) = " + raw
			}
			r.col.addItem(
				name,
				protocol.CompletionItemKindConstant,
				detail,
				"",
				2,
			)
		}
	}
}

func (r *completionResolver) addSpecialHierarchyItems() {
	container, containerFile := r.containerScopeAndSymbol()
	thisDetail := "this"
	var thisDoc string
	if container != nil {
		if container.Name != "" && !container.IsInEach {
			if container.Detail != "" {
				thisDetail = "this (" + container.Detail + " " +
					container.Name + ")"
			} else {
				thisDetail = "this (" + container.Name + ")"
			}
		}
		thisDoc = container.Doc
	}
	r.col.addItem(
		"this",
		protocol.CompletionItemKindVariable,
		thisDetail,
		thisDoc,
		1,
	)

	if container != nil && !container.IsDevice && !container.IsInEach {
		if pSym, _ := r.nav.resolveParentOfObject(
			container,
			containerFile,
		); pSym != nil {
			pDetail := "parent"
			if pSym.Name != "" {
				if pSym.Detail != "" {
					pDetail = "parent (" + pSym.Detail + " " + pSym.Name + ")"
				} else {
					pDetail = "parent (" + pSym.Name + ")"
				}
			}
			r.col.addItem(
				"parent",
				protocol.CompletionItemKindVariable,
				pDetail,
				pSym.Doc,
				1,
			)
		}
	}

	devDetail := "device"
	var devDoc string
	if devSym, _ := r.nav.resolveDeviceSymbol(r.root); devSym != nil {
		if devSym.Name != "" && devSym.Name != "dev" {
			devDetail = "device " + devSym.Name
		}
		devDoc = devSym.Doc
	}
	r.col.addItem(
		"dev",
		protocol.CompletionItemKindVariable,
		devDetail,
		devDoc,
		1,
	)

	if defSym, _ := r.nav.inheritance().resolveDefaultTarget(
		r.cctx.scope,
		r.root,
	); defSym != nil {
		detail := defSym.Detail
		if detail == "" {
			detail = "default method"
		}
		r.col.addItem(
			"default",
			protocol.CompletionItemKindMethod,
			detail,
			defSym.Doc,
			1,
		)
	}
}
