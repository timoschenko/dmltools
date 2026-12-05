// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

// SymbolKind represents the classification of a DML symbol.
type SymbolKind int

const (
	SymbolKindUnknown SymbolKind = iota
	SymbolKindTemplate
	SymbolKindMethod
	SymbolKindParam
	SymbolKindConstant
	SymbolKindTypedef
	SymbolKindObject
	SymbolKindVariable
	SymbolKindSession
	SymbolKindSaved
	SymbolKindHook
	SymbolKindExtern
	SymbolKindLogGroup
	SymbolKindParameter
	SymbolKindStruct
)

// Symbol represents a declared DML symbol with location and hierarchy.
type Symbol struct {
	Name         string
	Kind         SymbolKind
	URI          uri.URI
	NameRange    protocol.Range
	FullRange    protocol.Range
	Parent       *Symbol
	Children     map[string]*Symbol
	Scope        *Scope
	Templates    []string
	IsConst      bool
	IsStatic     bool
	IsAbstract   bool
	IsFunc       bool
	IsDefinition bool
}

// ScopeKind defines whether a scope is global, object, method, or block.
type ScopeKind int

const (
	ScopeGlobal ScopeKind = iota
	ScopeObject
	ScopeMethod
	ScopeBlock
)

// Scope represents a lexical or hierarchical scope in DML source.
type Scope struct {
	Kind     ScopeKind
	Owner    *Symbol
	Parent   *Scope
	Symbols  map[string]*Symbol
	Children []*Scope
	Range    protocol.Range
}

// ImportInfo records an import statement in a DML document.
type ImportInfo struct {
	Path  string
	Range protocol.Range
}

// FileSymbols aggregates symbols, scopes, and imports for a single file.
type FileSymbols struct {
	URI             uri.URI
	GlobalScope     *Scope
	Imports         []ImportInfo
	DeviceSymbol    *Symbol
	DeviceTemplates []string
}

func positionLessOrEqual(a, b protocol.Position) bool {
	if a.Line < b.Line {
		return true
	}
	if a.Line > b.Line {
		return false
	}
	return a.Character <= b.Character
}

func rangeContains(r protocol.Range, pos protocol.Position) bool {
	return positionLessOrEqual(r.Start, pos) &&
		positionLessOrEqual(pos, r.End)
}

// EnclosingScope locates the innermost scope containing pos.
func (s *Scope) EnclosingScope(pos protocol.Position) *Scope {
	if !rangeContains(s.Range, pos) {
		return nil
	}
	for _, child := range s.Children {
		if enc := child.EnclosingScope(pos); enc != nil {
			return enc
		}
	}
	return s
}

func toProtoRange(src *dmlast.Source, sp dmlast.Span) protocol.Range {
	if src == nil || !sp.IsValid() {
		return protocol.Range{}
	}
	r := src.UTF16Range(sp)
	return protocol.Range{
		Start: protocol.Position{Line: r.StartLine, Character: r.StartChar},
		End:   protocol.Position{Line: r.EndLine, Character: r.EndChar},
	}
}

func identNames(ids []*dmlast.Ident) []string {
	if len(ids) == 0 {
		return nil
	}
	res := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != nil && id.Name != "" {
			res = append(res, id.Name)
		}
	}
	return res
}

type symbolCollector struct {
	src          *dmlast.Source
	fileSymbols  *FileSymbols
	currentScope *Scope
	currentObj   *Symbol
}

func (c *symbolCollector) parentObj() *Symbol {
	if c.currentObj != nil {
		return c.currentObj
	}
	return c.fileSymbols.DeviceSymbol
}

func (c *symbolCollector) attachToObjOrDevice(name string, sym *Symbol) {
	if c.currentObj != nil {
		if c.currentObj.Children != nil {
			c.currentObj.Children[name] = sym
		}
		return
	}
	if c.fileSymbols.DeviceSymbol != nil {
		c.fileSymbols.DeviceSymbol.Children[name] = sym
	}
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
		Range:   toProtoRange(c.src, sp),
	}
	c.currentScope.Children = append(c.currentScope.Children, scope)
	sym.Scope = scope
	c.currentScope = scope
	c.currentObj = sym
}

func (c *symbolCollector) pushBlockScope(sp dmlast.Span) *Scope {
	scope := &Scope{
		Kind:    ScopeBlock,
		Range:   toProtoRange(c.src, sp),
		Parent:  c.currentScope,
		Owner:   c.currentScope.Owner,
		Symbols: make(map[string]*Symbol),
	}
	c.currentScope.Children = append(c.currentScope.Children, scope)
	c.currentScope = scope
	return scope
}

func (c *symbolCollector) enter(node dmlast.Node) bool {
	switch n := node.(type) {
	case *dmlast.File:
		c.fileSymbols.GlobalScope.Range = toProtoRange(c.src, n.Span())
		c.currentScope = c.fileSymbols.GlobalScope

	case *dmlast.DeviceDecl:
		if n.Name == nil || n.Name.Name == "" {
			return false
		}
		sym := &Symbol{
			Name:         n.Name.Name,
			Kind:         SymbolKindObject,
			URI:          c.fileSymbols.URI,
			NameRange:    toProtoRange(c.src, n.Name.NodeSpan),
			FullRange:    toProtoRange(c.src, n.NodeSpan),
			Children:     make(map[string]*Symbol),
			Templates:    c.fileSymbols.DeviceTemplates,
			IsDefinition: true,
		}
		c.fileSymbols.DeviceSymbol = sym
		c.currentScope.Symbols[n.Name.Name] = sym

	case *dmlast.ImportDecl:
		if n.Path != "" || n.RawPath != "" {
			c.fileSymbols.Imports = append(
				c.fileSymbols.Imports,
				ImportInfo{
					Path:  n.Path,
					Range: toProtoRange(c.src, n.NodeSpan),
				},
			)
		}

	case *dmlast.TemplateDecl:
		name := ""
		var nameRange protocol.Range
		if n.Name != nil {
			name = n.Name.Name
			nameRange = toProtoRange(c.src, n.Name.NodeSpan)
		}
		sym := &Symbol{
			Name:         name,
			Kind:         SymbolKindTemplate,
			URI:          c.fileSymbols.URI,
			NameRange:    nameRange,
			FullRange:    toProtoRange(c.src, n.NodeSpan),
			Parent:       c.currentObj,
			Children:     make(map[string]*Symbol),
			Templates:    identNames(n.Templates),
			IsDefinition: true,
		}
		if name != "" {
			c.currentScope.Symbols[name] = sym
			if c.currentObj != nil {
				c.currentObj.Children[name] = sym
			}
		}
		c.pushObjScope(sym, n.NodeSpan)

	case *dmlast.InEachDecl:
		sym := &Symbol{
			Kind:      SymbolKindObject,
			URI:       c.fileSymbols.URI,
			FullRange: toProtoRange(c.src, n.NodeSpan),
			Parent:    c.parentObj(),
			Children:  make(map[string]*Symbol),
			Templates: identNames(n.Templates),
		}
		c.pushObjScope(sym, n.NodeSpan)

	case *dmlast.ObjectDecl:
		name := ""
		var nameRange protocol.Range
		if n.Name != nil {
			name = n.Name.Name
			nameRange = toProtoRange(c.src, n.Name.NodeSpan)
		}
		sym := &Symbol{
			Name:         name,
			Kind:         SymbolKindObject,
			URI:          c.fileSymbols.URI,
			NameRange:    nameRange,
			FullRange:    toProtoRange(c.src, n.NodeSpan),
			Parent:       c.parentObj(),
			Children:     make(map[string]*Symbol),
			Templates:    identNames(n.Templates),
			IsDefinition: true,
		}
		if name != "" {
			c.currentScope.Symbols[name] = sym
			c.attachToObjOrDevice(name, sym)
		}
		c.pushObjScope(sym, n.NodeSpan)

	case *dmlast.IsTemplateDecl:
		for _, id := range n.Templates {
			if id == nil || id.Name == "" {
				continue
			}
			if c.currentObj != nil {
				c.currentObj.Templates = append(
					c.currentObj.Templates,
					id.Name,
				)
			} else {
				c.fileSymbols.DeviceTemplates = append(
					c.fileSymbols.DeviceTemplates,
					id.Name,
				)
				if c.fileSymbols.DeviceSymbol != nil {
					c.fileSymbols.DeviceSymbol.Templates = c.fileSymbols.DeviceTemplates
				}
			}
		}

	case *dmlast.MethodDecl:
		return c.enterMethod(n)

	case *dmlast.VarDecl:
		c.enterVarDecl(n)

	case *dmlast.HookDecl:
		if n.Name == nil || n.Name.Name == "" {
			return true
		}
		hookSym := &Symbol{
			Name:      n.Name.Name,
			Kind:      SymbolKindHook,
			URI:       c.fileSymbols.URI,
			NameRange: toProtoRange(c.src, n.Name.NodeSpan),
			FullRange: toProtoRange(c.src, n.NodeSpan),
			Parent:    c.parentObj(),
		}
		c.currentScope.Symbols[n.Name.Name] = hookSym
		c.attachToObjOrDevice(n.Name.Name, hookSym)

	case *dmlast.ParamDecl:
		if n.Name == nil || n.Name.Name == "" {
			return true
		}
		paramSym := &Symbol{
			Name:         n.Name.Name,
			Kind:         SymbolKindParam,
			URI:          c.fileSymbols.URI,
			NameRange:    toProtoRange(c.src, n.Name.NodeSpan),
			FullRange:    toProtoRange(c.src, n.NodeSpan),
			Parent:       c.parentObj(),
			IsDefinition: n.IsDefinition(),
		}
		c.currentScope.Symbols[n.Name.Name] = paramSym
		c.attachToObjOrDevice(n.Name.Name, paramSym)

	case *dmlast.ConstantDecl:
		if n.Name == nil || n.Name.Name == "" {
			return true
		}
		constSym := &Symbol{
			Name:         n.Name.Name,
			Kind:         SymbolKindConstant,
			URI:          c.fileSymbols.URI,
			NameRange:    toProtoRange(c.src, n.Name.NodeSpan),
			FullRange:    toProtoRange(c.src, n.NodeSpan),
			Parent:       c.currentObj,
			IsConst:      true,
			IsDefinition: true,
		}
		c.currentScope.Symbols[n.Name.Name] = constSym
		if c.currentObj != nil {
			c.currentObj.Children[n.Name.Name] = constSym
		}

	case *dmlast.TypedefDecl:
		c.enterTypedef(n)

	case *dmlast.ExternDecl:
		c.enterExtern(n)

	case *dmlast.LogGroupDecl:
		if n.Name == nil || n.Name.Name == "" {
			return true
		}
		logSym := &Symbol{
			Name:         n.Name.Name,
			Kind:         SymbolKindLogGroup,
			URI:          c.fileSymbols.URI,
			NameRange:    toProtoRange(c.src, n.Name.NodeSpan),
			FullRange:    toProtoRange(c.src, n.NodeSpan),
			IsDefinition: true,
		}
		c.currentScope.Symbols[n.Name.Name] = logSym

	case *dmlast.StructType:
		if c.currentScope != nil && n.HasBody && n.Tag != nil &&
			n.Tag.Name != "" {
			c.currentScope.Symbols[n.Tag.Name] = &Symbol{
				Name:         n.Tag.Name,
				Kind:         SymbolKindStruct,
				URI:          c.fileSymbols.URI,
				NameRange:    toProtoRange(c.src, n.Tag.NodeSpan),
				FullRange:    toProtoRange(c.src, n.NodeSpan),
				IsDefinition: true,
			}
		}

	case *dmlast.UnionType:
		if c.currentScope != nil && n.HasBody && n.Tag != nil &&
			n.Tag.Name != "" {
			c.currentScope.Symbols[n.Tag.Name] = &Symbol{
				Name:         n.Tag.Name,
				Kind:         SymbolKindStruct,
				URI:          c.fileSymbols.URI,
				NameRange:    toProtoRange(c.src, n.Tag.NodeSpan),
				FullRange:    toProtoRange(c.src, n.NodeSpan),
				IsDefinition: true,
			}
		}

	case *dmlast.ArrayDim:
		if c.currentScope != nil && n.Index != nil &&
			!n.Index.IsPlaceholder() && n.Index.Name != "" {
			r := toProtoRange(c.src, n.Index.NodeSpan)
			c.currentScope.Symbols[n.Index.Name] = &Symbol{
				Name:         n.Index.Name,
				Kind:         SymbolKindVariable,
				URI:          c.fileSymbols.URI,
				NameRange:    r,
				FullRange:    r,
				Parent:       c.parentObj(),
				IsDefinition: true,
			}
		}

	case *dmlast.ForStmt:
		if c.currentScope != nil {
			c.pushBlockScope(n.NodeSpan)
		}

	case *dmlast.ForeachStmt:
		if c.currentScope != nil {
			scope := c.pushBlockScope(n.ScopeSpan)
			if n.Var != nil && !n.Var.IsPlaceholder() && n.Var.Name != "" {
				scope.Symbols[n.Var.Name] = &Symbol{
					Name:         n.Var.Name,
					Kind:         SymbolKindVariable,
					URI:          c.fileSymbols.URI,
					NameRange:    toProtoRange(c.src, n.Var.NodeSpan),
					FullRange:    toProtoRange(c.src, n.NodeSpan),
					Parent:       c.currentScope.Parent.Owner,
					IsDefinition: true,
				}
			}
		}

	case *dmlast.SelectStmt:
		if c.currentScope != nil {
			scope := c.pushBlockScope(n.ScopeSpan)
			if n.Var != nil && !n.Var.IsPlaceholder() && n.Var.Name != "" {
				scope.Symbols[n.Var.Name] = &Symbol{
					Name:         n.Var.Name,
					Kind:         SymbolKindVariable,
					URI:          c.fileSymbols.URI,
					NameRange:    toProtoRange(c.src, n.Var.NodeSpan),
					FullRange:    toProtoRange(c.src, n.NodeSpan),
					Parent:       c.currentScope.Parent.Owner,
					IsDefinition: true,
				}
			}
		}

	case *dmlast.AfterStmt:
		if c.currentScope != nil && n.HasArrow {
			scope := c.pushBlockScope(n.ScopeSpan)
			for _, id := range n.HookArgs {
				if id == nil || id.IsPlaceholder() || id.Name == "" {
					continue
				}
				r := toProtoRange(c.src, id.NodeSpan)
				scope.Symbols[id.Name] = &Symbol{
					Name:      id.Name,
					Kind:      SymbolKindParameter,
					URI:       c.fileSymbols.URI,
					NameRange: r,
					FullRange: r,
					Parent:    scope.Owner,
				}
			}
		}
	}
	return true
}

func (c *symbolCollector) exit(node dmlast.Node) {
	switch n := node.(type) {
	case *dmlast.TemplateDecl, *dmlast.InEachDecl, *dmlast.ObjectDecl:
		c.popScope()
		c.popObj()
	case *dmlast.MethodDecl:
		if n.Body != nil {
			c.popScope()
		}
	case *dmlast.ForStmt, *dmlast.ForeachStmt, *dmlast.SelectStmt:
		c.popScope()
	case *dmlast.AfterStmt:
		if n.HasArrow {
			c.popScope()
		}
	}
}

func (c *symbolCollector) enterMethod(n *dmlast.MethodDecl) bool {
	if n.Body == nil {
		if n.Name == nil || n.Name.Name == "" {
			return false
		}
		sym := &Symbol{
			Name:       n.Name.Name,
			Kind:       SymbolKindMethod,
			URI:        c.fileSymbols.URI,
			NameRange:  toProtoRange(c.src, n.Name.NodeSpan),
			FullRange:  toProtoRange(c.src, n.NodeSpan),
			Parent:     c.parentObj(),
			Children:   make(map[string]*Symbol),
			IsAbstract: n.Qualifiers.Shared,
		}
		c.currentScope.Symbols[n.Name.Name] = sym
		c.attachToObjOrDevice(n.Name.Name, sym)
		return false
	}

	name := ""
	var nameRange protocol.Range
	if n.Name != nil {
		name = n.Name.Name
		nameRange = toProtoRange(c.src, n.Name.NodeSpan)
	}
	sym := &Symbol{
		Name:         name,
		Kind:         SymbolKindMethod,
		URI:          c.fileSymbols.URI,
		NameRange:    nameRange,
		FullRange:    toProtoRange(c.src, n.NodeSpan),
		Parent:       c.parentObj(),
		Children:     make(map[string]*Symbol),
		IsDefinition: true,
	}
	if name != "" {
		c.currentScope.Symbols[name] = sym
		c.attachToObjOrDevice(name, sym)
	}

	scope := &Scope{
		Kind:    ScopeMethod,
		Owner:   sym,
		Parent:  c.currentScope,
		Symbols: make(map[string]*Symbol),
		Range:   toProtoRange(c.src, n.NodeSpan),
	}
	registerParamVar := func(pv *dmlast.ParamVar, fullSpan dmlast.Span) {
		if pv == nil || pv.Name == nil || pv.Name.IsPlaceholder() ||
			pv.Name.Name == "" {
			return
		}
		scope.Symbols[pv.Name.Name] = &Symbol{
			Name:      pv.Name.Name,
			Kind:      SymbolKindParameter,
			URI:       c.fileSymbols.URI,
			NameRange: toProtoRange(c.src, pv.Name.NodeSpan),
			FullRange: toProtoRange(c.src, fullSpan),
			Parent:    sym,
			IsConst:   pv.IsConst,
		}
	}
	for _, outParam := range n.Results {
		if outParam != nil {
			registerParamVar(outParam, outParam.NodeSpan)
		}
	}
	for _, inParam := range n.Params {
		if inParam != nil {
			registerParamVar(inParam, inParam.NodeSpan)
		}
	}

	c.currentScope.Children = append(c.currentScope.Children, scope)
	sym.Scope = scope
	c.currentScope = scope
	return true
}

func (c *symbolCollector) enterVarDecl(n *dmlast.VarDecl) {
	if c.currentScope == nil {
		return
	}
	kind := SymbolKindVariable
	isStatic := false
	switch n.Storage {
	case dmlast.StorageSession:
		kind = SymbolKindSession
		isStatic = true
	case dmlast.StorageSaved:
		kind = SymbolKindSaved
		isStatic = true
	case dmlast.StorageStatic:
		isStatic = true
	}

	inObjectOrGlobal := c.currentScope.Kind == ScopeGlobal ||
		c.currentScope.Kind == ScopeObject
	parent := c.currentScope.Owner
	attachToObj := false
	if inObjectOrGlobal &&
		(n.Storage == dmlast.StorageSession ||
			n.Storage == dmlast.StorageSaved) {
		parent = c.parentObj()
		attachToObj = true
	}

	fullRange := toProtoRange(c.src, n.NodeSpan)
	isDef := n.Init != nil
	for _, fv := range n.Vars {
		if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() ||
			fv.Name.Name == "" {
			continue
		}
		sym := &Symbol{
			Name:         fv.Name.Name,
			Kind:         kind,
			URI:          c.fileSymbols.URI,
			NameRange:    toProtoRange(c.src, fv.Name.NodeSpan),
			FullRange:    fullRange,
			Parent:       parent,
			IsConst:      fv.IsConst,
			IsStatic:     isStatic,
			IsFunc:       fv.IsFunc,
			IsDefinition: isDef,
		}
		c.currentScope.Symbols[fv.Name.Name] = sym
		if attachToObj {
			c.attachToObjOrDevice(fv.Name.Name, sym)
		}
	}
}

func (c *symbolCollector) enterTypedef(n *dmlast.TypedefDecl) {
	if n.Var == nil || n.Var.Name == nil || n.Var.Name.Name == "" {
		return
	}
	kind := SymbolKindTypedef
	if dmlast.IsCompositeType(n.Var.Type) {
		kind = SymbolKindStruct
	}
	c.currentScope.Symbols[n.Var.Name.Name] = &Symbol{
		Name:         n.Var.Name.Name,
		Kind:         kind,
		URI:          c.fileSymbols.URI,
		NameRange:    toProtoRange(c.src, n.Var.Name.NodeSpan),
		FullRange:    toProtoRange(c.src, n.NodeSpan),
		IsConst:      n.Var.IsConst,
		IsFunc:       n.Var.IsFunc,
		IsDefinition: true,
	}
}

func (c *symbolCollector) enterExtern(n *dmlast.ExternDecl) {
	if n.Var == nil || n.Var.Name == nil || n.Var.Name.Name == "" {
		return
	}
	kind := SymbolKindExtern
	if n.IsTypedef {
		kind = SymbolKindTypedef
		if dmlast.IsCompositeType(n.Var.Type) {
			kind = SymbolKindStruct
		}
	}
	c.currentScope.Symbols[n.Var.Name.Name] = &Symbol{
		Name:      n.Var.Name.Name,
		Kind:      kind,
		URI:       c.fileSymbols.URI,
		NameRange: toProtoRange(c.src, n.Var.Name.NodeSpan),
		FullRange: toProtoRange(c.src, n.NodeSpan),
		IsConst:   n.Var.IsConst,
		IsFunc:    n.Var.IsFunc,
	}
}

// ExtractFileSymbols builds the symbol hierarchy and scopes from a parsed AST.
func ExtractFileSymbols(docURI uri.URI, file *dmlast.File) *FileSymbols {
	fs := &FileSymbols{
		URI: docURI,
		GlobalScope: &Scope{
			Kind:    ScopeGlobal,
			Symbols: make(map[string]*Symbol),
			Range: protocol.Range{
				Start: protocol.Position{Line: 0, Character: 0},
				End:   protocol.Position{Line: 1 << 30, Character: 1 << 30},
			},
		},
	}
	if file == nil {
		return fs
	}
	collector := &symbolCollector{
		src:          file.Source,
		fileSymbols:  fs,
		currentScope: fs.GlobalScope,
	}
	dmlast.WalkFunc(file, collector.enter, collector.exit)
	return fs
}

// DeviceOrGlobalSymbol returns DeviceSymbol if present, or creates a synthetic
// device symbol representing the global scope and device templates for files
// that omit a 'device <name>;' declaration.
func (fs *FileSymbols) DeviceOrGlobalSymbol() *Symbol {
	if fs == nil {
		return nil
	}
	if fs.DeviceSymbol != nil {
		return fs.DeviceSymbol
	}
	sym := &Symbol{
		Name:      "dev",
		Kind:      SymbolKindObject,
		URI:       fs.URI,
		Children:  make(map[string]*Symbol),
		Templates: fs.DeviceTemplates,
	}
	if fs.GlobalScope != nil {
		for name, s := range fs.GlobalScope.Symbols {
			if isDeviceMemberKind(s.Kind) {
				sym.Children[name] = s
			}
		}
	}
	return sym
}
