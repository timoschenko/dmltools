// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"slices"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

type exprResolver struct {
	nav *navContext
}

func unwrapTypeWrappers(t dmlast.TypeExpr) dmlast.TypeExpr {
	for t != nil {
		switch v := t.(type) {
		case dmlast.QualifiedType:
			t = v.Elem()
		case dmlast.PointerType:
			t = v.Elem()
		case dmlast.ArrayType:
			t = v.Elem()
		case dmlast.VectType:
			t = v.Elem()
		default:
			return t
		}
	}
	return nil
}

func unwrapOneIndexLayer(t dmlast.TypeExpr) dmlast.TypeExpr {
	for t != nil {
		switch v := t.(type) {
		case dmlast.QualifiedType:
			t = v.Elem()
		case dmlast.ArrayType:
			return v.Elem()
		case dmlast.PointerType:
			return v.Elem()
		case dmlast.VectType:
			return v.Elem()
		default:
			return t
		}
	}
	return nil
}

func unwrapCallTargetFuncType(t dmlast.TypeExpr) dmlast.FuncType {
	for t != nil {
		switch v := t.(type) {
		case dmlast.FuncType:
			return v
		case dmlast.QualifiedType:
			t = v.Elem()
		case dmlast.PointerType:
			t = v.Elem()
		default:
			return nil
		}
	}
	return nil
}

func (r exprResolver) lookupTypeOrTemplateByName(
	name string,
	scope *Scope,
	ownerFile *workspaceFile,
) (*Symbol, *workspaceFile) {
	isType := func(s *Symbol) bool {
		return s != nil && (s.Kind == SymbolKindTypedef ||
			s.Kind == SymbolKindStruct ||
			s.Kind == SymbolKindTemplate)
	}
	return r.nav.lookupScopedSymbol(name, scope, ownerFile, isType)
}

func (r exprResolver) lookupStructTag(
	tag string,
	scope *Scope,
	ownerFile *workspaceFile,
) (*Symbol, *workspaceFile) {
	isStructDef := func(s *Symbol) bool {
		return s != nil && s.Kind == SymbolKindStruct && s.IsDefinition
	}
	if sym, f := r.nav.lookupScopedSymbol(
		tag,
		scope,
		ownerFile,
		isStructDef,
	); sym != nil {
		return sym, f
	}
	return r.nav.lookupScopedSymbol(
		tag,
		scope,
		ownerFile,
		func(s *Symbol) bool {
			return s != nil && s.Kind == SymbolKindStruct
		},
	)
}

func (r exprResolver) resolveEffectiveType(
	sym *Symbol,
	ownerFile *workspaceFile,
	visited map[symbolKey]struct{},
) (dmlast.TypeExpr, *Scope, *workspaceFile) {
	if sym == nil {
		return nil, nil, nil
	}
	if sym.TypeExpr != nil {
		return sym.TypeExpr, sym.DefScope, ownerFile
	}
	key := makeSymbolKey(sym)
	if key != (symbolKey{}) {
		if _, seen := visited[key]; seen {
			return nil, nil, nil
		}
		visited[key] = struct{}{}
		defer delete(visited, key)
	}
	if sym.Kind == SymbolKindParam && sym.Name != "" {
		owner := sym.Parent
		if owner == nil && ownerFile != nil && ownerFile.Symbols != nil {
			owner = ownerFile.Symbols.DeviceOrGlobalSymbol()
		}
		parentFile := r.nav.fileForSymbol(owner, ownerFile)
		checkContainer := func(
			container *Symbol,
			file *workspaceFile,
		) (dmlast.TypeExpr, *Scope, *workspaceFile) {
			for _, mem := range containerMemberDecls(
				container,
				sym.Name,
				SymbolKindParam,
			) {
				if mem.TypeExpr != nil {
					return mem.TypeExpr, mem.DefScope, r.nav.fileForSymbol(
						mem,
						file,
					)
				}
			}
			return nil, nil, nil
		}
		if te, sc, f := checkContainer(owner, parentFile); te != nil {
			return te, sc, f
		}
		var resType dmlast.TypeExpr
		var resScope *Scope
		var resFile *workspaceFile
		r.nav.inheritance().walkInheritedContainers(
			owner,
			parentFile,
			walkOnce,
			func(container *Symbol, file *workspaceFile, _ int) bool {
				if te, sc, f := checkContainer(container, file); te != nil {
					resType, resScope, resFile = te, sc, f
					return false
				}
				return true
			},
		)
		if resType != nil {
			return resType, resScope, resFile
		}
	}
	if sym.HookExpr != nil {
		hookVal := r.resolveExpr(sym.HookExpr, sym.DefScope, ownerFile, visited)
		if hookVal.Symbol != nil &&
			sym.HookArgIndex >= 0 &&
			sym.HookArgIndex < len(hookVal.Symbol.HookParams) {
			fv := hookVal.Symbol.HookParams[sym.HookArgIndex]
			if fv != nil && fv.Type() != nil {
				return fv.Type(), hookVal.Symbol.DefScope, hookVal.OwnerFile
			}
		}
	}
	return nil, nil, nil
}

func (r exprResolver) resolveTypeToSymbol(
	t dmlast.TypeExpr,
	scope *Scope,
	ownerFile *workspaceFile,
	visited map[symbolKey]struct{},
	chaseAliases bool,
) (*Symbol, *workspaceFile, dmlast.TypeExpr) {
	base := unwrapTypeWrappers(t)
	if base == nil {
		return nil, nil, nil
	}
	switch v := base.(type) {
	case dmlast.NamedType:
		if v.IsBuiltin() || v.Name() == nil || v.Name().Name() == "" {
			return nil, nil, nil
		}
		sym, f := r.lookupTypeOrTemplateByName(
			v.Name().Name(),
			scope,
			ownerFile,
		)
		if sym == nil {
			return nil, nil, nil
		}
		if chaseAliases && sym.Kind == SymbolKindTypedef &&
			sym.TypeExpr != nil {
			key := makeSymbolKey(sym)
			if key != (symbolKey{}) {
				if _, seen := visited[key]; !seen {
					visited[key] = struct{}{}
					defer delete(visited, key)
					if nextSym, nextFile, nextType := r.resolveTypeToSymbol(
						sym.TypeExpr,
						sym.DefScope,
						f,
						visited,
						true,
					); nextSym != nil || nextType != nil {
						return nextSym, nextFile, nextType
					}
				}
			}
		}
		return sym, f, v

	case dmlast.TaggedType:
		if v.HasBody() {
			if v.Tag() != nil && v.Tag().Name() != "" &&
				ownerFile != nil && ownerFile.AST != nil &&
				ownerFile.Symbols != nil {
				r := toProtoRange(ownerFile.AST.Source(), v.Tag().Span())
				if sym, ok := ownerFile.Symbols.ByNameRange[r]; ok {
					return sym, ownerFile, v
				}
			}
			return nil, ownerFile, v
		}
		if v.Tag() != nil && v.Tag().Name() != "" {
			sym, f := r.lookupStructTag(v.Tag().Name(), scope, ownerFile)
			return sym, f, v
		}
		return nil, nil, nil

	case dmlast.LayoutType, dmlast.BitfieldsType:
		return nil, ownerFile, v

	case dmlast.SequenceType:
		if v.Template() != nil && v.Template().Name() != "" {
			sym, f := r.nav.lookupTemplate(v.Template().Name(), ownerFile)
			return sym, f, v
		}
		return nil, nil, nil

	case dmlast.TypeofType:
		if v.Expr() == nil {
			return nil, nil, nil
		}
		val := r.resolveExpr(v.Expr(), scope, ownerFile, visited)
		if val.Symbol != nil && (val.Symbol.Kind == SymbolKindObject ||
			val.Symbol.Kind == SymbolKindTemplate) {
			return val.Symbol, val.OwnerFile, nil
		}
		if val.TypeExpr != nil {
			tScope := val.TypeScope
			if tScope == nil {
				tScope = scope
			}
			tFile := val.TypeFile
			if tFile == nil {
				tFile = val.OwnerFile
			}
			if val.Symbol != nil {
				key := makeSymbolKey(val.Symbol)
				if key != (symbolKey{}) {
					if _, seen := visited[key]; seen {
						return nil, nil, nil
					}
					visited[key] = struct{}{}
					defer delete(visited, key)
				}
			}
			return r.resolveTypeToSymbol(
				val.TypeExpr,
				tScope,
				tFile,
				visited,
				chaseAliases,
			)
		}
		if val.Symbol != nil {
			eff, effScope, effFile := r.resolveEffectiveType(
				val.Symbol,
				val.OwnerFile,
				visited,
			)
			if eff != nil {
				key := makeSymbolKey(val.Symbol)
				if key != (symbolKey{}) {
					if _, seen := visited[key]; seen {
						return nil, nil, nil
					}
					visited[key] = struct{}{}
					defer delete(visited, key)
				}
				return r.resolveTypeToSymbol(
					eff,
					effScope,
					effFile,
					visited,
					chaseAliases,
				)
			}
		}
		return nil, nil, nil

	case dmlast.FuncType:
		if chaseAliases && v.Elem() != nil {
			return r.resolveTypeToSymbol(
				v.Elem(),
				scope,
				ownerFile,
				visited,
				true,
			)
		}
		return nil, nil, nil
	}
	return nil, nil, nil
}

func (r exprResolver) resolvedValueForSymbol(
	sym *Symbol,
	file *workspaceFile,
	visited map[symbolKey]struct{},
) resolvedValue {
	if sym == nil {
		return resolvedValue{}
	}
	te, ts, tf := r.resolveEffectiveType(sym, file, visited)
	return resolvedValue{
		Symbol:    sym,
		OwnerFile: file,
		TypeExpr:  te,
		TypeScope: ts,
		TypeFile:  tf,
	}
}

func (r exprResolver) lookupMemberOnValue(
	base resolvedValue,
	memberName string,
	visited map[symbolKey]struct{},
) resolvedValue {
	if memberName == "" {
		return resolvedValue{}
	}
	if memberName == "this" {
		return base
	}
	if memberName == "parent" && base.Symbol != nil &&
		(base.Symbol.Kind == SymbolKindObject ||
			base.Symbol.Kind == SymbolKindTemplate) {
		sym, f := r.nav.resolveParentOfObject(base.Symbol, base.OwnerFile)
		if sym != nil {
			return resolvedValue{Symbol: sym, OwnerFile: f}
		}
		return resolvedValue{}
	}

	inh := r.nav.inheritance()
	if base.Symbol != nil {
		if mem, memFile := inh.lookupMemberInSymbol(
			base.Symbol,
			memberName,
			base.OwnerFile,
		); mem != nil {
			return r.resolvedValueForSymbol(mem, memFile, visited)
		}
	}

	typeExpr := base.TypeExpr
	typeScope := base.TypeScope
	typeOwnerFile := base.TypeFile
	if base.Symbol != nil {
		if typeExpr == nil {
			typeExpr, typeScope, typeOwnerFile = r.resolveEffectiveType(
				base.Symbol,
				base.OwnerFile,
				visited,
			)
		}
		if typeScope == nil {
			typeScope = base.Symbol.DefScope
		}
	}
	if typeOwnerFile == nil {
		typeOwnerFile = base.OwnerFile
	}
	if typeExpr == nil {
		return resolvedValue{}
	}
	typeSym, typeFile, resolvedType := r.resolveTypeToSymbol(
		typeExpr,
		typeScope,
		typeOwnerFile,
		visited,
		true,
	)
	if typeSym != nil {
		if mem, memFile := inh.lookupMemberInSymbol(
			typeSym,
			memberName,
			typeFile,
		); mem != nil {
			return r.resolvedValueForSymbol(mem, memFile, visited)
		}
	}
	if resolvedType != nil && typeFile != nil && typeFile.AST != nil {
		for _, fv := range dmlast.CompositeMembers(resolvedType) {
			if fv == nil || fv.Name() == nil ||
				fv.Name().Name() != memberName {
				continue
			}
			nameRange := toProtoRange(typeFile.AST.Source(), fv.Name().Span())
			if typeFile.Symbols != nil {
				if indexed, ok := typeFile.Symbols.ByNameRange[nameRange]; ok &&
					indexed != nil {
					return r.resolvedValueForSymbol(indexed, typeFile, visited)
				}
			}
			fSym := &Symbol{
				Name:      fv.Name().Name(),
				Kind:      SymbolKindField,
				URI:       typeFile.URI,
				NameRange: nameRange,
				FullRange: toProtoRange(typeFile.AST.Source(), fv.Span()),
				TypeExpr:  fv.Type(),
				IsConst:   fv.IsConst(),
				IsFunc:    fv.IsFunc(),
			}
			return resolvedValue{
				Symbol:    fSym,
				OwnerFile: typeFile,
				TypeExpr:  fv.Type(),
				TypeFile:  typeFile,
			}
		}
	}
	return resolvedValue{}
}

func (r exprResolver) resolveExpr(
	expr dmlast.Expr,
	scope *Scope,
	ownerFile *workspaceFile,
	visited map[symbolKey]struct{},
) resolvedValue {
	if expr == nil {
		return resolvedValue{}
	}
	switch e := expr.(type) {
	case dmlast.Ident:
		sym, f := r.nav.resolveBaseIdent(e.Name(), scope, ownerFile)
		return r.resolvedValueForSymbol(sym, f, visited)

	case dmlast.KeywordExpr:
		switch e.TokenKind() {
		case dmlast.TokenThis:
			sym, f := r.nav.resolveBaseIdent("this", scope, ownerFile)
			return resolvedValue{Symbol: sym, OwnerFile: f}
		case dmlast.TokenDefault:
			sym, f := r.nav.inheritance().resolveDefaultTarget(scope, ownerFile)
			if sym != nil {
				return resolvedValue{
					Symbol:    sym,
					OwnerFile: f,
					TypeExpr:  sym.TypeExpr,
				}
			}
		}
		return resolvedValue{}

	case dmlast.ParenExpr:
		return r.resolveExpr(e.X(), scope, ownerFile, visited)

	case dmlast.MemberExpr:
		if e.MemberKeyword() == dmlast.TokenDefault {
			sym, f := r.nav.inheritance().resolveDefaultTarget(scope, ownerFile)
			if sym != nil {
				return resolvedValue{
					Symbol:    sym,
					OwnerFile: f,
					TypeExpr:  sym.TypeExpr,
				}
			}
			return resolvedValue{}
		}
		base := r.resolveExpr(e.X(), scope, ownerFile, visited)
		if e.MemberKeyword() == dmlast.TokenThis {
			return base
		}
		if e.Member() == nil {
			return resolvedValue{}
		}
		return r.lookupMemberOnValue(base, e.Member().Name(), visited)

	case dmlast.IndexExpr:
		base := r.resolveExpr(e.X(), scope, ownerFile, visited)
		if base.Symbol != nil && (base.Symbol.Kind == SymbolKindObject ||
			base.Symbol.Kind == SymbolKindTemplate) {
			return base
		}
		if base.TypeExpr != nil {
			base.Symbol = nil
			base.TypeExpr = unwrapOneIndexLayer(base.TypeExpr)
		}
		return base

	case dmlast.UnaryExpr:
		base := r.resolveExpr(e.X(), scope, ownerFile, visited)
		if e.Op() == dmlast.TokenMul && base.TypeExpr != nil {
			t := base.TypeExpr
			for {
				q, isQ := t.(dmlast.QualifiedType)
				if !isQ {
					break
				}
				t = q.Elem()
			}
			if ptr, ok := t.(dmlast.PointerType); ok {
				base.Symbol = nil
				base.TypeExpr = ptr.Elem()
			}
		}
		return base

	case dmlast.CastExpr, dmlast.NewExpr:
		if typed, ok := e.(dmlast.Typed); ok {
			return resolvedValue{
				OwnerFile: ownerFile,
				TypeExpr:  typed.Type(),
				TypeScope: scope,
				TypeFile:  ownerFile,
			}
		}

	case dmlast.CallExpr:
		callee := r.resolveExpr(e.Fun(), scope, ownerFile, visited)
		if callee.Symbol != nil && callee.Symbol.Kind == SymbolKindMethod {
			return resolvedValue{
				OwnerFile: callee.OwnerFile,
				TypeExpr:  callee.Symbol.TypeExpr,
				TypeScope: callee.Symbol.DefScope,
				TypeFile:  callee.OwnerFile,
			}
		}
		ftExpr := callee.TypeExpr
		ftScope := callee.TypeScope
		ftFile := callee.TypeFile
		if ftExpr == nil && callee.Symbol != nil && callee.Symbol.IsFunc {
			ftExpr = callee.Symbol.TypeExpr
			ftScope = callee.Symbol.DefScope
			ftFile = callee.OwnerFile
		}
		if ftFile == nil {
			ftFile = callee.OwnerFile
		}
		if ft := unwrapCallTargetFuncType(ftExpr); ft != nil {
			return resolvedValue{
				OwnerFile: ftFile,
				TypeExpr:  ft.Elem(),
				TypeScope: ftScope,
				TypeFile:  ftFile,
			}
		}
		return resolvedValue{}
	}
	return resolvedValue{}
}

func (r exprResolver) resolveDesignatedField(
	cur dmlast.Cursor,
	init dmlast.DesignatedInit,
	scope *Scope,
	ownerFile *workspaceFile,
) resolvedValue {
	if init == nil || init.Field() == nil || init.Field().Name() == "" {
		return resolvedValue{}
	}
	// Walk upward from CompoundLit through nested DesignatedInits to find the
	// enclosing typed construct (CastExpr, VarDecl, ParamDecl, AssignStmt).
	var fieldPath []string
	fieldPath = append(fieldPath, init.Field().Name())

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
			return resolvedValue{}
		}
	}

foundRoot:
	visited := make(map[symbolKey]struct{})
	var val resolvedValue
	if rootType != nil {
		val = resolvedValue{
			OwnerFile: ownerFile,
			TypeExpr:  rootType,
			TypeScope: scope,
			TypeFile:  ownerFile,
		}
	} else if rootExpr != nil {
		val = r.resolveExpr(rootExpr, scope, ownerFile, visited)
	} else {
		return resolvedValue{}
	}

	for _, segName := range slices.Backward(fieldPath) {
		val = r.lookupMemberOnValue(val, segName, visited)
		if val.Symbol == nil {
			return resolvedValue{}
		}
	}
	return val
}

func (r exprResolver) resolveChainStrings(
	chain []string,
	scope *Scope,
	ownerFile *workspaceFile,
) (*Symbol, *workspaceFile) {
	if len(chain) == 0 {
		return nil, nil
	}
	curSym, curFile := r.nav.resolveBaseIdent(chain[0], scope, ownerFile)
	if curSym == nil {
		return nil, nil
	}
	visited := make(map[symbolKey]struct{})
	val := r.resolvedValueForSymbol(curSym, curFile, visited)
	for _, seg := range chain[1:] {
		val = r.lookupMemberOnValue(val, seg, visited)
		if val.Symbol == nil {
			return nil, nil
		}
	}
	return val.Symbol, val.OwnerFile
}
