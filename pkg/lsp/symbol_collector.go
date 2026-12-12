// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

func toProtoRange(src *dmlast.Source, sp dmlast.Span) protocol.Range {
	if src == nil || !sp.IsValid() {
		return protocol.Range{}
	}
	r := src.UTF16Range(sp)
	return protocol.Range{
		Start: protocol.Position{
			Line:      r.StartLine(),
			Character: r.StartChar(),
		},
		End: protocol.Position{
			Line:      r.EndLine(),
			Character: r.EndChar(),
		},
	}
}

func validIdentName(id dmlast.Ident) (string, bool) {
	if id == nil || id.IsPlaceholder() || id.Name() == "" {
		return "", false
	}
	return id.Name(), true
}

func isCompositeWithBody(t dmlast.TypeExpr) bool {
	for t != nil {
		if w, ok := t.(dmlast.WrappedType); ok {
			t = w.Elem()
			continue
		}
		if tt, ok := t.(dmlast.TaggedType); ok {
			return tt.HasBody()
		}
		return dmlast.IsCompositeType(t)
	}
	return false
}

func identNames(ids []dmlast.Ident) []string {
	if len(ids) == 0 {
		return nil
	}
	res := make([]string, 0, len(ids))
	for _, id := range ids {
		if name, ok := validIdentName(id); ok {
			res = append(res, name)
		}
	}
	return res
}

func eachTemplateFromIter(iter dmlast.Expr) string {
	for iter != nil {
		switch e := iter.(type) {
		case dmlast.ParenExpr:
			iter = e.X()
		case dmlast.EachExpr:
			if e.Template() != nil {
				return e.Template().Name()
			}
			return ""
		default:
			return ""
		}
	}
	return ""
}

type symbolCollector struct {
	src              *dmlast.Source
	fileSymbols      *FileSymbols
	currentScope     *Scope
	currentObj       *Symbol
	pushedScopes     map[dmlast.Node]bool
	noScopeBlocks    map[dmlast.Node]bool
	inExternDecl     bool
	externDirectType dmlast.TypeExpr
}

// ExtractFileSymbols builds the symbol hierarchy and scopes from a parsed AST.
func ExtractFileSymbols(docURI uri.URI, file dmlast.File) *FileSymbols {
	fs := &FileSymbols{
		URI: docURI,
		GlobalScope: &Scope{
			Kind:    ScopeGlobal,
			Symbols: make(map[string]*Symbol),
			Decls:   make(map[string][]*Symbol),
			Range: protocol.Range{
				Start: protocol.Position{Line: 0, Character: 0},
				End:   protocol.Position{Line: 1 << 30, Character: 1 << 30},
			},
		},
		ByNameRange: make(map[protocol.Range]*Symbol),
		Implements:  make(map[string][]*Symbol),
	}
	if file == nil || file.IsDML12() {
		return fs
	}
	collector := &symbolCollector{
		src:           file.Source(),
		fileSymbols:   fs,
		currentScope:  fs.GlobalScope,
		pushedScopes:  make(map[dmlast.Node]bool),
		noScopeBlocks: make(map[dmlast.Node]bool),
	}
	dmlast.WalkFunc(file, collector.enter, collector.exit)
	return fs
}

func (c *symbolCollector) recordSymbol(sym *Symbol) {
	if sym == nil {
		return
	}
	if sym.NameRange != (protocol.Range{}) {
		c.fileSymbols.ByNameRange[sym.NameRange] = sym
	}
}

func (c *symbolCollector) registerInScope(
	scope *Scope,
	name string,
	sym *Symbol,
) {
	if scope == nil || name == "" || sym == nil {
		return
	}
	sym.DefScope = scope
	if scope.Decls == nil {
		scope.Decls = make(map[string][]*Symbol)
	}
	scope.Decls[name] = append(scope.Decls[name], sym)
	if scope.Symbols == nil {
		scope.Symbols = make(map[string]*Symbol)
	}
	if existing, exists := scope.Symbols[name]; exists {
		if existing.IsDefinition && !sym.IsDefinition {
			return
		}
	}
	scope.Symbols[name] = sym
}

func (c *symbolCollector) parentObj() *Symbol {
	if c.currentObj != nil {
		return c.currentObj
	}
	return c.fileSymbols.DeviceSymbol
}

func (c *symbolCollector) attachToObjOrDevice(name string, sym *Symbol) {
	if name == "" || sym == nil {
		return
	}
	target := c.currentObj
	if target == nil {
		target = c.fileSymbols.DeviceSymbol
	}
	if target == nil || target.Children == nil {
		return
	}
	if existing, exists := target.Children[name]; exists {
		if existing.IsDefinition && !sym.IsDefinition {
			return
		}
	}
	target.Children[name] = sym
}

func (c *symbolCollector) popObj() {
	if c.currentObj == nil {
		return
	}
	if c.currentObj.Parent == c.fileSymbols.DeviceSymbol {
		c.currentObj = nil
		return
	}
	c.currentObj = c.currentObj.Parent
}

func (c *symbolCollector) popScope() {
	if c.currentScope != nil && c.currentScope.Parent != nil {
		c.currentScope = c.currentScope.Parent
	}
}

func (c *symbolCollector) pushObjScope(
	sym *Symbol,
	sp dmlast.Span,
) {
	scope := &Scope{
		Kind:    ScopeObject,
		Owner:   sym,
		Parent:  c.currentScope,
		Symbols: make(map[string]*Symbol),
		Decls:   make(map[string][]*Symbol),
		Range:   toProtoRange(c.src, sp),
	}
	c.currentScope.Children = append(c.currentScope.Children, scope)
	sym.Scope = scope
	c.currentScope = scope
	c.currentObj = sym
}

func (c *symbolCollector) pushBlockScope(sp dmlast.Span) *Scope {
	var owner *Symbol
	if c.currentScope != nil {
		owner = c.currentScope.Owner
	}
	scope := &Scope{
		Kind:    ScopeBlock,
		Range:   toProtoRange(c.src, sp),
		Parent:  c.currentScope,
		Owner:   owner,
		Symbols: make(map[string]*Symbol),
		Decls:   make(map[string][]*Symbol),
	}
	c.currentScope.Children = append(c.currentScope.Children, scope)
	c.currentScope = scope
	return scope
}

func (c *symbolCollector) populateCompositeChildren(
	parent *Symbol,
	t dmlast.TypeExpr,
	scope *Scope,
) {
	if parent == nil || t == nil {
		return
	}
	fields := dmlast.CompositeMembers(t)
	if len(fields) == 0 {
		return
	}
	if parent.Children == nil {
		parent.Children = make(map[string]*Symbol, len(fields))
	}
	for _, fv := range fields {
		if fv == nil {
			continue
		}
		name, ok := validIdentName(fv.Name())
		if !ok {
			continue
		}
		nameRange := toProtoRange(c.src, fv.Name().Span())
		if existing, exists := c.fileSymbols.ByNameRange[nameRange]; exists &&
			existing.Kind == SymbolKindField {
			parent.Children[name] = existing
			continue
		}
		fSym := &Symbol{
			Name:         name,
			Kind:         SymbolKindField,
			Detail:       formatFieldVarType(fv),
			URI:          c.fileSymbols.URI,
			NameRange:    nameRange,
			FullRange:    toProtoRange(c.src, fv.Span()),
			Parent:       parent,
			DefScope:     scope,
			TypeExpr:     fv.Type(),
			IsConst:      fv.IsConst(),
			IsFunc:       fv.IsFunc(),
			IsDefinition: true,
		}
		parent.Children[name] = fSym
		c.recordSymbol(fSym)
		if isCompositeWithBody(fv.Type()) {
			c.populateCompositeChildren(fSym, fv.Type(), scope)
		}
	}
}

func (c *symbolCollector) newSigScope(owner *Symbol) *Scope {
	return &Scope{
		Kind:   ScopeMethod,
		Owner:  owner,
		Parent: c.currentScope,
	}
}

func (c *symbolCollector) recordTypedParam(
	p dmlast.TypedBinding,
	scope *Scope,
	owner *Symbol,
	register bool,
) {
	if p == nil {
		return
	}
	name, ok := validIdentName(p.Name())
	if !ok {
		return
	}
	pSym := &Symbol{
		Name:      name,
		Kind:      SymbolKindParameter,
		Detail:    formatTypedBinding(p, false),
		URI:       c.fileSymbols.URI,
		NameRange: toProtoRange(c.src, p.Name().Span()),
		FullRange: toProtoRange(c.src, p.Span()),
		Parent:    owner,
		DefScope:  scope,
		TypeExpr:  p.Type(),
		IsConst:   p.IsConst(),
	}
	if pv, isParam := p.(dmlast.ParamVar); isParam {
		if dt := formatTypedBinding(pv, pv.IsInline()); dt != "" {
			pSym.Detail = dt
		}
	}
	if isCompositeWithBody(p.Type()) {
		c.populateCompositeChildren(pSym, p.Type(), scope)
	}
	if register {
		c.registerInScope(scope, name, pSym)
	}
	c.recordSymbol(pSym)
}

func (c *symbolCollector) recordSignatureParams(
	fields []dmlast.FieldVar,
	parent *Symbol,
) {
	if len(fields) == 0 {
		return
	}
	sigScope := c.newSigScope(parent)
	for _, fv := range fields {
		if fv != nil {
			c.recordTypedParam(fv, sigScope, parent, false)
		}
	}
}

func (c *symbolCollector) enter(node dmlast.Node) bool {
	switch n := node.(type) {
	case dmlast.File:
		if n.Span().IsValid() {
			c.fileSymbols.GlobalScope.Range = toProtoRange(c.src, n.Span())
		}
		c.currentScope = c.fileSymbols.GlobalScope

	case dmlast.DeviceDecl:
		name, ok := validIdentName(n.Name())
		if !ok {
			return false
		}
		sym := &Symbol{
			Name:         name,
			Kind:         SymbolKindObject,
			Detail:       "device",
			Doc:          cleanCommentGroup(n.Doc()),
			URI:          c.fileSymbols.URI,
			NameRange:    toProtoRange(c.src, n.Name().Span()),
			FullRange:    toProtoRange(c.src, n.Span()),
			Children:     make(map[string]*Symbol),
			Templates:    c.fileSymbols.DeviceTemplates,
			IsDefinition: true,
			IsDevice:     true,
		}
		c.fileSymbols.DeviceSymbol = sym
		c.fileSymbols.Objects = append(c.fileSymbols.Objects, sym)
		c.registerInScope(c.currentScope, name, sym)
		c.recordSymbol(sym)

	case dmlast.ImportDecl:
		if n.Path() != "" || n.RawPath() != "" {
			c.fileSymbols.Imports = append(
				c.fileSymbols.Imports,
				ImportInfo{
					Path:  n.Path(),
					Range: toProtoRange(c.src, n.Span()),
				},
			)
		}

	case dmlast.TemplateDecl:
		name, ok := validIdentName(n.Name())
		var nameRange protocol.Range
		if ok {
			nameRange = toProtoRange(c.src, n.Name().Span())
		}
		tmpls := identNames(n.Templates())
		sym := &Symbol{
			Name:         name,
			Kind:         SymbolKindTemplate,
			Detail:       formatTemplateDetail(tmpls),
			Doc:          cleanCommentGroup(n.Doc()),
			URI:          c.fileSymbols.URI,
			NameRange:    nameRange,
			FullRange:    toProtoRange(c.src, n.Span()),
			Parent:       c.currentObj,
			Children:     make(map[string]*Symbol),
			Templates:    tmpls,
			IsDefinition: true,
		}
		if ok {
			c.registerInScope(c.currentScope, name, sym)
			if c.currentObj != nil {
				c.currentObj.Children[name] = sym
			}
			c.fileSymbols.Templates = append(c.fileSymbols.Templates, sym)
		}
		c.recordSymbol(sym)
		c.pushObjScope(sym, n.Span())

	case dmlast.InEachDecl:
		tmpls := identNames(n.Templates())
		sym := &Symbol{
			Kind:      SymbolKindObject,
			URI:       c.fileSymbols.URI,
			FullRange: toProtoRange(c.src, n.Span()),
			Parent:    c.parentObj(),
			Children:  make(map[string]*Symbol),
			Templates: tmpls,
			IsInEach:  true,
		}
		block := &InEachBlock{
			Templates:     tmpls,
			TemplatesSpan: toProtoRange(c.src, n.TemplatesSpan()),
			FullRange:     toProtoRange(c.src, n.Span()),
			URI:           c.fileSymbols.URI,
			OwnerScope:    c.currentScope,
			Symbol:        sym,
		}
		c.currentScope.InEachBlocks = append(
			c.currentScope.InEachBlocks,
			block,
		)
		c.fileSymbols.InEachBlocks = append(c.fileSymbols.InEachBlocks, block)
		c.pushObjScope(sym, n.Span())

	case dmlast.ObjectDecl:
		name, ok := validIdentName(n.Name())
		var nameRange protocol.Range
		if ok {
			nameRange = toProtoRange(c.src, n.Name().Span())
		}
		sym := &Symbol{
			Name:       name,
			Kind:       SymbolKindObject,
			ObjectKind: n.ObjectKind(),
			Detail:     formatObjectDetail(c.src, n),
			Doc: combineSymbolDoc(
				n.Doc(),
				extractObjectDescText(n.Desc()),
			),
			URI:          c.fileSymbols.URI,
			NameRange:    nameRange,
			FullRange:    toProtoRange(c.src, n.Span()),
			Parent:       c.parentObj(),
			Children:     make(map[string]*Symbol),
			Templates:    identNames(n.Templates()),
			IsDefinition: true,
		}
		if ok {
			c.registerInScope(c.currentScope, name, sym)
			c.attachToObjOrDevice(name, sym)
			if n.ObjectKind() == dmlast.ObjectImplement {
				c.fileSymbols.Implements[name] = append(
					c.fileSymbols.Implements[name],
					sym,
				)
			}
		}
		c.fileSymbols.Objects = append(c.fileSymbols.Objects, sym)
		c.recordSymbol(sym)
		c.pushObjScope(sym, n.Span())

	case dmlast.IsTemplateDecl:
		for _, id := range n.Templates() {
			name, ok := validIdentName(id)
			if !ok {
				continue
			}
			if c.currentObj != nil {
				c.currentObj.Templates = append(
					c.currentObj.Templates,
					name,
				)
			} else {
				c.fileSymbols.DeviceTemplates = append(
					c.fileSymbols.DeviceTemplates,
					name,
				)
				if c.fileSymbols.DeviceSymbol != nil {
					c.fileSymbols.DeviceSymbol.Templates = c.fileSymbols.DeviceTemplates
				}
			}
		}

	case dmlast.MethodDecl:
		return c.enterMethod(n)

	case dmlast.VarDecl:
		c.enterVarDecl(n)

	case dmlast.HookDecl:
		name, ok := validIdentName(n.Name())
		if !ok {
			return true
		}
		hookSym := &Symbol{
			Name:       name,
			Kind:       SymbolKindHook,
			Detail:     formatHookDetail(n.Params()),
			Doc:        cleanCommentGroup(n.Doc()),
			URI:        c.fileSymbols.URI,
			NameRange:  toProtoRange(c.src, n.Name().Span()),
			FullRange:  toProtoRange(c.src, n.Span()),
			Parent:     c.parentObj(),
			HookParams: n.Params(),
		}
		c.registerInScope(c.currentScope, name, hookSym)
		c.attachToObjOrDevice(name, hookSym)
		c.recordSymbol(hookSym)
		c.recordSignatureParams(n.Params(), hookSym)

	case dmlast.FuncType, dmlast.HookType:
		var owner *Symbol
		if c.currentScope != nil {
			owner = c.currentScope.Owner
		}
		if fpl, ok := node.(dmlast.FieldParamList); ok {
			c.recordSignatureParams(fpl.Params(), owner)
		}

	case dmlast.ParamDecl:
		name, ok := validIdentName(n.Name())
		if !ok {
			return true
		}
		isDef := n.IsDefinition()
		isDefault := n.Op() == dmlast.ParamDefault ||
			n.Op() == dmlast.ParamNewDefault
		paramSym := &Symbol{
			Name:         name,
			Kind:         SymbolKindParam,
			Detail:       formatParamDetail(n),
			Doc:          cleanCommentGroup(n.Doc()),
			URI:          c.fileSymbols.URI,
			NameRange:    toProtoRange(c.src, n.Name().Span()),
			FullRange:    toProtoRange(c.src, n.Span()),
			Parent:       c.parentObj(),
			TypeExpr:     n.Type(),
			IsDefault:    isDefault,
			IsDefinition: isDef,
		}
		if isCompositeWithBody(n.Type()) {
			c.populateCompositeChildren(paramSym, n.Type(), c.currentScope)
		}
		c.registerInScope(c.currentScope, name, paramSym)
		c.attachToObjOrDevice(name, paramSym)
		c.recordSymbol(paramSym)

	case dmlast.ConstantDecl:
		name, ok := validIdentName(n.Name())
		if !ok {
			return true
		}
		constSym := &Symbol{
			Name:         name,
			Kind:         SymbolKindConstant,
			Detail:       "constant",
			Doc:          cleanCommentGroup(n.Doc()),
			URI:          c.fileSymbols.URI,
			NameRange:    toProtoRange(c.src, n.Name().Span()),
			FullRange:    toProtoRange(c.src, n.Span()),
			Parent:       c.currentObj,
			IsConst:      true,
			IsDefinition: true,
		}
		c.registerInScope(c.currentScope, name, constSym)
		if c.currentObj != nil {
			c.currentObj.Children[name] = constSym
		}
		c.recordSymbol(constSym)

	case dmlast.TypedefDecl:
		c.enterTypedef(n)

	case dmlast.ExternDecl:
		c.inExternDecl = true
		if n.IsTypedef() && n.Var() != nil {
			c.externDirectType = n.Var().Type()
		}
		c.enterExtern(n)

	case dmlast.LogGroupDecl:
		name, ok := validIdentName(n.Name())
		if !ok {
			return true
		}
		logSym := &Symbol{
			Name:         name,
			Kind:         SymbolKindLogGroup,
			Detail:       "loggroup",
			Doc:          cleanCommentGroup(n.Doc()),
			URI:          c.fileSymbols.URI,
			NameRange:    toProtoRange(c.src, n.Name().Span()),
			FullRange:    toProtoRange(c.src, n.Span()),
			IsDefinition: true,
		}
		c.registerInScope(c.currentScope, name, logSym)
		c.recordSymbol(logSym)

	case dmlast.TaggedType:
		if c.currentScope != nil {
			if name, ok := validIdentName(n.Tag()); ok {
				if n.HasBody() {
					sym := &Symbol{
						Name:         name,
						Kind:         SymbolKindStruct,
						Detail:       dmlast.FormatType(n),
						URI:          c.fileSymbols.URI,
						NameRange:    toProtoRange(c.src, n.Tag().Span()),
						FullRange:    toProtoRange(c.src, n.Span()),
						TypeExpr:     n,
						IsExtern:     c.inExternDecl,
						IsDefinition: true,
					}
					c.populateCompositeChildren(sym, n, c.currentScope)
					c.registerInScope(c.currentScope, name, sym)
					c.recordSymbol(sym)
				} else if c.inExternDecl && n == c.externDirectType {
					sym := &Symbol{
						Name:         name,
						Kind:         SymbolKindStruct,
						Detail:       dmlast.FormatType(n),
						URI:          c.fileSymbols.URI,
						NameRange:    toProtoRange(c.src, n.Tag().Span()),
						FullRange:    toProtoRange(c.src, n.Span()),
						TypeExpr:     n,
						IsExtern:     true,
						IsForward:    true,
						IsDefinition: false,
					}
					c.registerInScope(c.currentScope, name, sym)
					c.recordSymbol(sym)
				}
			}
		}

	case dmlast.ArrayDim:
		if c.currentScope != nil {
			if name, ok := validIdentName(n.Index()); ok {
				r := toProtoRange(c.src, n.Index().Span())
				sym := &Symbol{
					Name:         name,
					Kind:         SymbolKindVariable,
					Detail:       "array index",
					URI:          c.fileSymbols.URI,
					NameRange:    r,
					FullRange:    r,
					Parent:       c.parentObj(),
					IsDefinition: true,
				}
				c.registerInScope(c.currentScope, name, sym)
				c.recordSymbol(sym)
			}
		}

	case dmlast.IfStmt:
		if n.IsPreproc() {
			if body := n.Body(); body != nil {
				c.noScopeBlocks[body] = true
			}
			if els := n.Else(); els != nil {
				c.noScopeBlocks[els] = true
			}
		}

	case dmlast.BlockStmt:
		if c.currentScope != nil &&
			(c.currentScope.Kind == ScopeMethod ||
				c.currentScope.Kind == ScopeBlock) &&
			!c.noScopeBlocks[n] &&
			n.Span().IsValid() {
			c.pushBlockScope(n.Span())
			c.pushedScopes[n] = true
		}

	case dmlast.ForStmt:
		if c.currentScope != nil {
			c.pushBlockScope(n.Span())
			c.pushedScopes[n] = true
		}

	case dmlast.IterStmt:
		if c.currentScope != nil {
			scope := c.pushBlockScope(n.ScopeSpan())
			c.pushedScopes[n] = true
			if name, ok := validIdentName(n.Var()); ok {
				eachTmpl := eachTemplateFromIter(n.Iter())
				detail := "each"
				if eachTmpl != "" {
					detail = "each " + eachTmpl
				}
				varRange := toProtoRange(c.src, n.Var().Span())
				fullRange := varRange
				if n.Iter() != nil && n.Iter().Span().IsValid() {
					iterRange := toProtoRange(c.src, n.Iter().Span())
					fullRange = protocol.Range{
						Start: toProtoRange(c.src, n.Span()).Start,
						End:   iterRange.End,
					}
				}
				sym := &Symbol{
					Name:         name,
					Kind:         SymbolKindVariable,
					Detail:       detail,
					URI:          c.fileSymbols.URI,
					NameRange:    varRange,
					FullRange:    fullRange,
					Parent:       c.currentScope.Parent.Owner,
					EachTemplate: eachTmpl,
					IsDefinition: true,
				}
				c.registerInScope(scope, name, sym)
				c.recordSymbol(sym)
			}
		}

	case dmlast.AfterStmt:
		if c.currentScope != nil && n.HasArrow() {
			scope := c.pushBlockScope(n.ScopeSpan())
			c.pushedScopes[n] = true
			for i, id := range n.HookArgs() {
				name, ok := validIdentName(id)
				if !ok {
					continue
				}
				r := toProtoRange(c.src, id.Span())
				sym := &Symbol{
					Name:         name,
					Kind:         SymbolKindParameter,
					URI:          c.fileSymbols.URI,
					NameRange:    r,
					FullRange:    r,
					Parent:       scope.Owner,
					HookExpr:     n.Delay(),
					HookArgIndex: i,
				}
				c.registerInScope(scope, name, sym)
				c.recordSymbol(sym)
			}
		}
	}
	return true
}

func (c *symbolCollector) exit(node dmlast.Node) {
	switch n := node.(type) {
	case dmlast.TemplateDecl, dmlast.InEachDecl, dmlast.ObjectDecl:
		c.popScope()
		c.popObj()
	case dmlast.MethodDecl:
		if n.Body() != nil {
			delete(c.noScopeBlocks, n.Body())
			c.popScope()
		}
	case dmlast.ExternDecl:
		c.inExternDecl = false
		c.externDirectType = nil
	case dmlast.IfStmt:
		if n.IsPreproc() {
			if body := n.Body(); body != nil {
				delete(c.noScopeBlocks, body)
			}
			if els := n.Else(); els != nil {
				delete(c.noScopeBlocks, els)
			}
		}
	case dmlast.BlockStmt, dmlast.ForStmt, dmlast.IterStmt, dmlast.AfterStmt:
		if c.pushedScopes[n] {
			delete(c.pushedScopes, n)
			c.popScope()
		}
	}
}

func (c *symbolCollector) enterMethod(n dmlast.MethodDecl) bool {
	var retType dmlast.TypeExpr
	if res := n.Results(); len(res) == 1 && res[0] != nil {
		retType = res[0].Type()
	}

	name, hasName := validIdentName(n.Name())
	var nameRange protocol.Range
	if hasName {
		nameRange = toProtoRange(c.src, n.Name().Span())
	}

	methodDetail := formatMethodDetail(n)
	methodDoc := cleanCommentGroup(n.Doc())

	if n.Body() == nil {
		var sym *Symbol
		if hasName {
			sym = &Symbol{
				Name:      name,
				Kind:      SymbolKindMethod,
				Detail:    methodDetail,
				Doc:       methodDoc,
				URI:       c.fileSymbols.URI,
				NameRange: nameRange,
				FullRange: toProtoRange(c.src, n.Span()),
				Parent:    c.parentObj(),
				TypeExpr:  retType,
				IsDefault: n.IsDefault(),
			}
			c.registerInScope(c.currentScope, name, sym)
			c.attachToObjOrDevice(name, sym)
			c.recordSymbol(sym)
		}
		sigScope := c.newSigScope(sym)
		for _, outParam := range n.Results() {
			if outParam != nil {
				c.recordTypedParam(outParam, sigScope, sym, false)
			}
		}
		for _, inParam := range n.Params() {
			if inParam != nil {
				c.recordTypedParam(inParam, sigScope, sym, false)
			}
		}
		return true
	}

	sym := &Symbol{
		Name:         name,
		Kind:         SymbolKindMethod,
		Detail:       methodDetail,
		Doc:          methodDoc,
		URI:          c.fileSymbols.URI,
		NameRange:    nameRange,
		FullRange:    toProtoRange(c.src, n.Span()),
		Parent:       c.parentObj(),
		TypeExpr:     retType,
		IsDefault:    n.IsDefault(),
		IsDefinition: true,
	}
	if hasName {
		c.registerInScope(c.currentScope, name, sym)
		c.attachToObjOrDevice(name, sym)
	}
	c.recordSymbol(sym)

	scope := &Scope{
		Kind:    ScopeMethod,
		Owner:   sym,
		Parent:  c.currentScope,
		Symbols: make(map[string]*Symbol),
		Decls:   make(map[string][]*Symbol),
		Range:   toProtoRange(c.src, n.Span()),
	}
	for _, outParam := range n.Results() {
		if outParam != nil {
			c.recordTypedParam(outParam, scope, sym, true)
		}
	}
	for _, inParam := range n.Params() {
		if inParam != nil {
			c.recordTypedParam(inParam, scope, sym, true)
		}
	}

	c.currentScope.Children = append(c.currentScope.Children, scope)
	sym.Scope = scope
	c.currentScope = scope
	c.noScopeBlocks[n.Body()] = true
	return true
}

func (c *symbolCollector) enterVarDecl(n dmlast.VarDecl) {
	if c.currentScope == nil {
		return
	}
	kind := SymbolKindVariable
	storageName := ""
	isStatic := false
	switch n.Storage() {
	case dmlast.StorageSession:
		kind = SymbolKindSession
		storageName = "session"
		isStatic = true
	case dmlast.StorageSaved:
		kind = SymbolKindSaved
		storageName = "saved"
		isStatic = true
	case dmlast.StorageStatic:
		storageName = "static"
		isStatic = true
	}

	inObjectOrGlobal := c.currentScope.Kind == ScopeGlobal ||
		c.currentScope.Kind == ScopeObject
	parent := c.currentScope.Owner
	attachToObj := false
	if inObjectOrGlobal &&
		(n.Storage() == dmlast.StorageSession ||
			n.Storage() == dmlast.StorageSaved) {
		parent = c.parentObj()
		attachToObj = true
	}

	fullRange := toProtoRange(c.src, n.Span())
	docText := cleanCommentGroup(n.Doc())
	isDef := n.Init() != nil
	for _, fv := range n.Vars() {
		if fv == nil {
			continue
		}
		name, ok := validIdentName(fv.Name())
		if !ok {
			continue
		}
		sym := &Symbol{
			Name:         name,
			Kind:         kind,
			Detail:       formatVarDetail(storageName, fv),
			Doc:          docText,
			URI:          c.fileSymbols.URI,
			NameRange:    toProtoRange(c.src, fv.Name().Span()),
			FullRange:    fullRange,
			Parent:       parent,
			TypeExpr:     fv.Type(),
			IsConst:      fv.IsConst(),
			IsStatic:     isStatic,
			IsFunc:       fv.IsFunc(),
			IsDefinition: isDef,
		}
		if isCompositeWithBody(fv.Type()) {
			c.populateCompositeChildren(sym, fv.Type(), c.currentScope)
		}
		c.registerInScope(c.currentScope, name, sym)
		if attachToObj {
			c.attachToObjOrDevice(name, sym)
		}
		c.recordSymbol(sym)
	}
}

func (c *symbolCollector) enterTypedef(n dmlast.TypedefDecl) {
	fv := n.Var()
	if fv == nil {
		return
	}
	name, ok := validIdentName(fv.Name())
	if !ok {
		return
	}
	kind := SymbolKindTypedef
	hasCompositeBody := isCompositeWithBody(fv.Type())
	if hasCompositeBody {
		kind = SymbolKindStruct
	}
	sym := &Symbol{
		Name:         name,
		Kind:         kind,
		Detail:       formatVarDetail("typedef", fv),
		Doc:          cleanCommentGroup(n.Doc()),
		URI:          c.fileSymbols.URI,
		NameRange:    toProtoRange(c.src, fv.Name().Span()),
		FullRange:    toProtoRange(c.src, n.Span()),
		TypeExpr:     fv.Type(),
		IsConst:      fv.IsConst(),
		IsFunc:       fv.IsFunc(),
		IsDefinition: true,
	}
	if hasCompositeBody {
		c.populateCompositeChildren(sym, fv.Type(), c.currentScope)
	}
	c.registerInScope(c.currentScope, name, sym)
	c.recordSymbol(sym)
}

func (c *symbolCollector) enterExtern(n dmlast.ExternDecl) {
	fv := n.Var()
	if fv == nil {
		return
	}
	name, ok := validIdentName(fv.Name())
	if !ok {
		return
	}
	hasCompositeBody := isCompositeWithBody(fv.Type())
	kind := SymbolKindExtern
	if n.IsTypedef() {
		kind = SymbolKindTypedef
		if hasCompositeBody {
			kind = SymbolKindStruct
		}
	}
	sym := &Symbol{
		Name:      name,
		Kind:      kind,
		Detail:    formatExternDetail(n),
		Doc:       cleanCommentGroup(n.Doc()),
		URI:       c.fileSymbols.URI,
		NameRange: toProtoRange(c.src, fv.Name().Span()),
		FullRange: toProtoRange(c.src, n.Span()),
		TypeExpr:  fv.Type(),
		IsConst:   fv.IsConst(),
		IsFunc:    fv.IsFunc(),
		IsExtern:  true,
	}
	if hasCompositeBody {
		c.populateCompositeChildren(sym, fv.Type(), c.currentScope)
	}
	c.registerInScope(c.currentScope, name, sym)
	c.recordSymbol(sym)
}
