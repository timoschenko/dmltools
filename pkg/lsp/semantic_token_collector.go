// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

type semanticTokenCollector struct {
	src     *dmlast.Source
	tokens  []dmlast.Token
	classes []tokenClass
	syms    *FileSymbols
	stack   []dmlast.Node
}

func (c *semanticTokenCollector) tokenAt(tokIdx int) *dmlast.Token {
	if tokIdx < 0 || tokIdx >= len(c.tokens) {
		return nil
	}
	return &c.tokens[tokIdx]
}

func (c *semanticTokenCollector) setTokenClass(
	tokIdx int,
	tokenType uint32,
	modifiers uint32,
) {
	if tokIdx < 0 || tokIdx >= len(c.classes) {
		return
	}
	c.classes[tokIdx] = tokenClass{
		tokenType: tokenType,
		modifiers: modifiers,
		active:    true,
	}
}

func (c *semanticTokenCollector) setIdentClass(
	id dmlast.Ident,
	tokenType uint32,
	modifiers uint32,
) {
	if id == nil {
		return
	}
	c.setTokenClass(id.TokIdx(), tokenType, modifiers)
}

func (c *semanticTokenCollector) clearToken(tokIdx int) {
	if tokIdx < 0 || tokIdx >= len(c.classes) {
		return
	}
	c.classes[tokIdx] = tokenClass{}
}

func (c *semanticTokenCollector) isActiveToken(tokIdx int) bool {
	if tokIdx < 0 || tokIdx >= len(c.classes) {
		return false
	}
	return c.classes[tokIdx].active
}

func (c *semanticTokenCollector) isIdentifierToken(tokIdx int) bool {
	tok := c.tokenAt(tokIdx)
	return tok != nil && tok.Kind() == dmlast.TokenIdentifier
}

func (c *semanticTokenCollector) posForSpan(sp dmlast.Span) protocol.Position {
	if c.src == nil || !sp.IsValid() {
		return protocol.Position{}
	}
	line0, char0 := c.src.UTF16Pos(sp.Start())
	return protocol.Position{Line: line0, Character: char0}
}

func (c *semanticTokenCollector) enter(node dmlast.Node) bool {
	if id, ok := node.(dmlast.Ident); ok {
		if tok := c.tokenAt(id.TokIdx()); tok != nil {
			if tok.Kind() != dmlast.TokenIdentifier ||
				dmlast.IsBuiltinTypeName(tok.Text()) {
				c.clearToken(id.TokIdx())
			}
		}
	}
	c.stack = append(c.stack, node)
	return true
}

func (c *semanticTokenCollector) parentNode() dmlast.Node {
	if len(c.stack) == 0 {
		return nil
	}
	return c.stack[len(c.stack)-1]
}

func (c *semanticTokenCollector) exit(node dmlast.Node) {
	if len(c.stack) > 0 {
		c.stack = c.stack[:len(c.stack)-1]
	}
	parent := c.parentNode()

	if templ, ok := node.(dmlast.Templated); ok {
		c.classifyTemplateRefs(templ.Templates())
	}
	if fpl, ok := node.(dmlast.FieldParamList); ok {
		c.classifyTypedBindings(fpl.Params(), semTokParameter)
	}
	if tt, ok := node.(dmlast.TaggedType); ok && tt.Tag() != nil {
		var mods uint32
		if tt.HasBody() {
			mods = semModDefinition
		}
		c.setIdentClass(tt.Tag(), semTokStruct, mods)
	}
	if ct, ok := node.(dmlast.CompositeType); ok {
		c.classifyTypedBindings(ct.Fields(), semTokProperty)
	}

	switch n := node.(type) {
	case dmlast.ProvisionalDecl:
		for _, id := range n.Features() {
			c.setIdentClass(id, semTokProperty, 0)
		}
	case dmlast.DeviceDecl:
		c.setIdentClass(n.Name(), semTokClass, semModDefinition)
	case dmlast.BitorderDecl:
		c.setTokenClass(n.EndianTokIdx(), semTokKeyword, 0)
	case dmlast.TemplateDecl:
		c.setIdentClass(n.Name(), semTokInterface, semModDefinition)
	case dmlast.ObjectDecl:
		c.setIdentClass(n.Name(), semTokClass, semModDefinition)
	case dmlast.ParamDecl:
		if n.Name() != nil {
			mods := semModDeclaration
			if n.IsDefinition() {
				mods = semModDefinition
			}
			c.setIdentClass(n.Name(), semTokProperty, mods)
		}
	case dmlast.MethodDecl:
		c.classifyMethod(n)
	case dmlast.VarDecl:
		c.classifyVarDecl(n)
	case dmlast.ConstantDecl:
		c.setIdentClass(
			n.Name(),
			semTokEnumMember,
			semModDefinition|semModReadonly,
		)
	case dmlast.LogGroupDecl:
		c.setIdentClass(n.Name(), semTokEnumMember, semModDefinition)
	case dmlast.TypedefDecl:
		fv := n.Var()
		if fv != nil && fv.Name() != nil && !fv.Name().IsPlaceholder() {
			tokType := semTokType
			if dmlast.IsCompositeType(fv.Type()) {
				tokType = semTokStruct
			}
			c.setIdentClass(fv.Name(), tokType, semModDefinition)
		}
	case dmlast.ExternDecl:
		c.classifyExternDecl(n)
	case dmlast.HookDecl:
		if n.Name() != nil {
			c.setIdentClass(n.Name(), semTokEvent, semModDeclaration)
		}
	case dmlast.TemplateRef:
		c.setIdentClass(n.Template(), semTokInterface, 0)
	case dmlast.NamedType:
		c.classifyNamedType(n)
	case dmlast.ArrayDim:
		if n.Index() != nil && !n.Index().IsPlaceholder() {
			c.setIdentClass(n.Index(), semTokVariable, semModDefinition)
		}
	case dmlast.IterStmt:
		if n.Var() != nil && !n.Var().IsPlaceholder() {
			c.setIdentClass(n.Var(), semTokVariable, semModDefinition)
		}
	case dmlast.AfterStmt:
		if n.HasArrow() {
			for _, id := range n.HookArgs() {
				if id != nil && !id.IsPlaceholder() {
					c.setIdentClass(id, semTokParameter, semModDeclaration)
				}
			}
		} else if n.UnitTokIdx() >= 0 {
			c.setTokenClass(n.UnitTokIdx(), semTokKeyword, 0)
		}
	case dmlast.GotoStmt:
		c.setIdentClass(n.Label(), semTokLabel, 0)
	case dmlast.LogStmt:
		if n.KindIsIdent() && n.KindTokIdx() >= 0 {
			c.setTokenClass(n.KindTokIdx(), semTokKeyword, 0)
		}
		if id, ok := n.Group().(dmlast.Ident); ok &&
			!c.isActiveToken(id.TokIdx()) {
			c.setIdentClass(id, semTokEnumMember, 0)
		}
	case dmlast.DesignatedInit:
		c.setIdentClass(n.Field(), semTokProperty, 0)
	case dmlast.BitSliceExpr:
		c.setIdentClass(n.Endian(), semTokKeyword, 0)
		if !isPostfixChild(parent, n) {
			c.resolveExprTokens(n, false, true)
		}
	case dmlast.MemberExpr:
		if !isPostfixChild(parent, n) {
			c.resolveExprTokens(n, false, true)
		}
	case dmlast.IndexExpr:
		if !isPostfixChild(parent, n) {
			c.resolveExprTokens(n, false, true)
		}
	case dmlast.CallExpr:
		if !isPostfixChild(parent, n) {
			c.resolveExprTokens(n, false, true)
		}
	case dmlast.NewExpr:
		if !isPostfixChild(parent, n) {
			c.resolveExprTokens(n, false, true)
		}
	case dmlast.UnaryExpr:
		if n.IsPostfix() && !isPostfixChild(parent, n) {
			c.resolveExprTokens(n, false, true)
		}
	case dmlast.Ident:
		if isValueIdent(parent, n) && !isPostfixChild(parent, n) {
			c.resolveExprTokens(n, false, true)
		}
	}
}

func (c *semanticTokenCollector) classifyTemplateRefs(refs []dmlast.Ident) {
	for _, ref := range refs {
		c.setIdentClass(ref, semTokInterface, 0)
	}
}

func (c *semanticTokenCollector) classifyTypedBindings(
	bindings []dmlast.FieldVar,
	tokType uint32,
) {
	for _, b := range bindings {
		c.classifyTypedBinding(b, tokType)
	}
}

func (c *semanticTokenCollector) classifyTypedBinding(
	b dmlast.TypedBinding,
	tokType uint32,
) {
	if b == nil || b.Name() == nil || b.Name().IsPlaceholder() {
		return
	}
	mods := semModDeclaration
	if b.IsConst() {
		mods |= semModReadonly
	}
	c.setIdentClass(b.Name(), tokType, mods)
}

func (c *semanticTokenCollector) classifyMethod(n dmlast.MethodDecl) {
	if n.Name() != nil {
		if n.Body() == nil {
			mods := semModDeclaration
			if n.Qualifiers().IsShared() {
				mods |= semModAbstract
			}
			c.setIdentClass(n.Name(), semTokMethod, mods)
		} else {
			c.setIdentClass(n.Name(), semTokMethod, semModDefinition)
		}
	}
	for _, p := range n.Params() {
		c.classifyTypedBinding(p, semTokParameter)
	}
	for _, r := range n.Results() {
		c.classifyTypedBinding(r, semTokParameter)
	}
}

func (c *semanticTokenCollector) classifyVarDecl(n dmlast.VarDecl) {
	isStatic := n.Storage() == dmlast.StorageSession ||
		n.Storage() == dmlast.StorageSaved ||
		n.Storage() == dmlast.StorageStatic
	isDef := n.Init() != nil

	for _, fv := range n.Vars() {
		if fv == nil || fv.Name() == nil || fv.Name().IsPlaceholder() {
			continue
		}
		mods := semModDeclaration
		if isDef {
			mods = semModDefinition
		}
		if isStatic {
			mods |= semModStatic
		}
		if fv.IsConst() && !fv.IsFunc() {
			mods |= semModReadonly
		}
		tokType := semTokVariable
		if fv.IsFunc() {
			tokType = semTokFunction
		}
		c.setIdentClass(fv.Name(), tokType, mods)
	}
}

func (c *semanticTokenCollector) classifyExternDecl(n dmlast.ExternDecl) {
	fv := n.Var()
	if fv == nil || fv.Name() == nil || fv.Name().IsPlaceholder() {
		return
	}
	if n.IsTypedef() {
		tokType := semTokType
		if dmlast.IsCompositeType(fv.Type()) {
			tokType = semTokStruct
		}
		c.setIdentClass(fv.Name(), tokType, semModDeclaration)
		return
	}
	tokType := semTokVariable
	if fv.IsFunc() {
		tokType = semTokFunction
	}
	mods := semModDeclaration
	if fv.IsConst() && !fv.IsFunc() {
		mods |= semModReadonly
	}
	c.setIdentClass(fv.Name(), tokType, mods)
}

func (c *semanticTokenCollector) classifyNamedType(n dmlast.NamedType) {
	if n.SignTokIdx() >= 0 &&
		(n.Name() == nil || c.isIdentifierToken(n.Name().TokIdx())) {
		c.setTokenClass(n.SignTokIdx(), semTokType, semModDefaultLibrary)
	}
	if n.Name() == nil {
		return
	}
	tok := c.tokenAt(n.Name().TokIdx())
	if tok == nil {
		return
	}
	if tok.Kind().IsBuiltinType() || tok.Kind() == dmlast.TokenSigned ||
		tok.Kind() == dmlast.TokenUnsigned {
		c.setTokenClass(n.Name().TokIdx(), semTokType, semModDefaultLibrary)
		return
	}
	if tok.Kind() == dmlast.TokenRegister {
		c.setTokenClass(n.Name().TokIdx(), semTokType, 0)
		return
	}
	if tok.Kind() != dmlast.TokenIdentifier {
		return
	}
	if dmlast.IsBuiltinTypeName(n.Name().Name()) {
		c.setTokenClass(n.Name().TokIdx(), semTokType, semModDefaultLibrary)
		return
	}
	sym := lookupLocalTypeSymbol(
		n.Name().Name(),
		c.posForSpan(tok.Span()),
		c.syms,
	)
	if sym != nil && sym.Kind == SymbolKindStruct {
		c.setTokenClass(n.Name().TokIdx(), semTokStruct, 0)
		return
	}
	c.setTokenClass(n.Name().TokIdx(), semTokType, 0)
}

func isPostfixChild(parent dmlast.Node, child dmlast.Expr) bool {
	if parent == nil || child == nil {
		return false
	}
	switch p := parent.(type) {
	case dmlast.MemberExpr:
		return p.X() == child
	case dmlast.IndexExpr:
		return p.X() == child
	case dmlast.BitSliceExpr:
		return p.X() == child
	case dmlast.CallExpr:
		return p.Fun() == child
	case dmlast.UnaryExpr:
		return p.IsPostfix() && p.X() == child
	default:
		return false
	}
}

func isValueIdent(parent dmlast.Node, id dmlast.Ident) bool {
	if parent == nil || id == nil {
		return false
	}
	switch p := parent.(type) {
	case dmlast.ProvisionalDecl,
		dmlast.DeviceDecl,
		dmlast.TemplateDecl,
		dmlast.InEachDecl,
		dmlast.IsTemplateDecl,
		dmlast.MethodDecl,
		dmlast.LogGroupDecl,
		dmlast.ParamVar,
		dmlast.TaggedType,
		dmlast.SequenceType,
		dmlast.NamedType,
		dmlast.GotoStmt:
		return false
	case dmlast.ArrayDim:
		return p.Bound() == id
	case dmlast.ObjectDecl:
		return p.Size() == id || p.Offset() == id || p.Desc() == id
	case dmlast.ParamDecl:
		return p.Value() == id
	case dmlast.HookDecl:
		return p.Name() != id
	case dmlast.ConstantDecl:
		return p.Value() == id
	case dmlast.FieldVar:
		return p.BitWidth() == id
	case dmlast.SelectStmt:
		return p.Iter() == id || p.Where() == id
	case dmlast.ForeachStmt:
		return p.Iter() == id
	case dmlast.AfterStmt:
		return p.Delay() == id || p.Call() == id
	case dmlast.MemberExpr:
		return p.X() == id
	case dmlast.BitSliceExpr:
		return p.Endian() != id
	case dmlast.EachExpr:
		return p.In() == id
	case dmlast.DesignatedInit:
		return p.Value() == id
	default:
		return true
	}
}

func (c *semanticTokenCollector) resolveExprTokens(
	expr dmlast.Expr,
	isCall bool,
	applyTokens bool,
) *Symbol {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case dmlast.Ident:
		return c.resolveIdentRoot(e, isCall, applyTokens)
	case dmlast.KeywordExpr:
		if e.TokenKind() == dmlast.TokenThis {
			var enclosingScope *Scope
			if c.syms != nil && c.syms.GlobalScope != nil {
				enclosingScope = c.syms.GlobalScope.EnclosingScope(
					c.posForSpan(e.Span()),
				)
			}
			return findEnclosingObject(enclosingScope, c.syms)
		}
		return nil
	case dmlast.ParenExpr:
		return c.resolveExprTokens(e.X(), false, false)
	case dmlast.MemberExpr:
		baseSym := c.resolveExprTokens(e.X(), false, applyTokens)
		return c.resolveMemberNode(baseSym, e, isCall, applyTokens)
	case dmlast.IndexExpr:
		// Array indexing preserves element/object symbol type.
		return c.resolveExprTokens(e.X(), false, applyTokens)
	case dmlast.BitSliceExpr:
		c.resolveExprTokens(e.X(), false, applyTokens)
		return nil
	case dmlast.CallExpr:
		c.resolveExprTokens(e.Fun(), true, applyTokens)
		return nil
	case dmlast.UnaryExpr:
		if e.IsPostfix() {
			c.resolveExprTokens(e.X(), false, applyTokens)
		}
		return nil
	default:
		return nil
	}
}

func (c *semanticTokenCollector) resolveIdentRoot(
	id dmlast.Ident,
	isCall bool,
	applyTokens bool,
) *Symbol {
	if id == nil {
		return nil
	}
	pos := c.posForSpan(id.Span())
	var enclosingScope *Scope
	if c.syms != nil && c.syms.GlobalScope != nil {
		enclosingScope = c.syms.GlobalScope.EnclosingScope(pos)
	}

	name := id.Name()
	sym := lookupLocalSymbol(name, enclosingScope, c.syms)
	if sym != nil {
		if applyTokens {
			tokType, mods := classifySymbolRef(sym)
			c.setIdentClass(id, tokType, mods)
		}
		return sym
	}
	if name == "dev" {
		if applyTokens {
			c.setIdentClass(id, semTokVariable, semModDefaultLibrary)
		}
		if c.syms != nil {
			return c.syms.DeviceOrGlobalSymbol()
		}
		return nil
	}
	if name == "parent" {
		if applyTokens {
			c.setIdentClass(id, semTokVariable, semModDefaultLibrary)
		}
		if enc := findEnclosingObject(enclosingScope, c.syms); enc != nil {
			return enc.Parent
		}
		return nil
	}
	if c.isIdentifierToken(id.TokIdx()) &&
		(name == "true" || name == "false" || name == "NULL") {
		if applyTokens {
			c.setIdentClass(id, semTokKeyword, 0)
		}
		return nil
	}
	if applyTokens && isCall {
		c.setIdentClass(id, semTokFunction, 0)
	}
	return nil
}

func (c *semanticTokenCollector) resolveMemberNode(
	curSym *Symbol,
	e dmlast.MemberExpr,
	isCall bool,
	applyTokens bool,
) *Symbol {
	if e == nil || e.MemberKeyword() != 0 || e.Member() == nil {
		return nil
	}
	var memSym *Symbol
	if curSym != nil {
		memSym = lookupLocalMember(curSym, e.Member().Name(), c.syms)
	}
	if memSym != nil {
		if applyTokens {
			tokType, mods := classifySymbolRef(memSym)
			c.setIdentClass(e.Member(), tokType, mods)
		}
		return memSym
	}
	if applyTokens {
		if isCall {
			c.setIdentClass(e.Member(), semTokMethod, 0)
		} else {
			c.setIdentClass(e.Member(), semTokProperty, 0)
		}
	}
	return nil
}

func findEnclosingObject(scope *Scope, syms *FileSymbols) *Symbol {
	for s := scope; s != nil; s = s.Parent {
		if s.Kind == ScopeObject && s.Owner != nil {
			return s.Owner
		}
	}
	if syms != nil {
		return syms.DeviceOrGlobalSymbol()
	}
	return nil
}

func lookupLocalTypeSymbol(
	name string,
	pos protocol.Position,
	syms *FileSymbols,
) *Symbol {
	if syms == nil || syms.GlobalScope == nil || name == "" {
		return nil
	}
	for s := syms.GlobalScope.EnclosingScope(pos); s != nil; s = s.Parent {
		if sym, ok := s.Symbols[name]; ok {
			if sym.Kind == SymbolKindStruct || sym.Kind == SymbolKindTypedef {
				return sym
			}
		}
	}
	return nil
}

func lookupLocalSymbol(
	name string,
	scope *Scope,
	syms *FileSymbols,
) *Symbol {
	if syms == nil || name == "" {
		return nil
	}
	for s := scope; s != nil; s = s.Parent {
		if sym, ok := s.Symbols[name]; ok {
			return sym
		}
		if s.Kind == ScopeObject && s.Owner != nil {
			visited := make(map[string]bool)
			if sym := lookupLocalTemplates(
				s.Owner.Templates,
				name,
				syms,
				visited,
			); sym != nil {
				return sym
			}
		}
	}
	if syms.DeviceSymbol != nil {
		if sym, ok := syms.DeviceSymbol.Children[name]; ok {
			return sym
		}
		visited := make(map[string]bool)
		if sym := lookupLocalTemplates(
			syms.DeviceTemplates,
			name,
			syms,
			visited,
		); sym != nil {
			return sym
		}
	} else if len(syms.DeviceTemplates) > 0 {
		visited := make(map[string]bool)
		if sym := lookupLocalTemplates(
			syms.DeviceTemplates,
			name,
			syms,
			visited,
		); sym != nil {
			return sym
		}
	}
	return nil
}

func lookupLocalMember(
	sym *Symbol,
	member string,
	syms *FileSymbols,
) *Symbol {
	if sym == nil || member == "" {
		return nil
	}
	if child, ok := sym.Children[member]; ok {
		return child
	}
	if len(sym.Templates) > 0 && syms != nil {
		visited := make(map[string]bool)
		if child := lookupLocalTemplates(
			sym.Templates,
			member,
			syms,
			visited,
		); child != nil {
			return child
		}
	}
	return nil
}

func lookupLocalTemplates(
	templates []string,
	member string,
	syms *FileSymbols,
	visited map[string]bool,
) *Symbol {
	if syms == nil || syms.GlobalScope == nil {
		return nil
	}
	for _, tplName := range templates {
		if visited[tplName] {
			continue
		}
		visited[tplName] = true
		tplSym, ok := syms.GlobalScope.Symbols[tplName]
		if !ok || tplSym.Kind != SymbolKindTemplate {
			continue
		}
		if child, ok := tplSym.Children[member]; ok {
			return child
		}
		if child := lookupLocalTemplates(
			tplSym.Templates,
			member,
			syms,
			visited,
		); child != nil {
			return child
		}
	}
	return nil
}
