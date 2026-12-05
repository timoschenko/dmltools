// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package main

import (
	"strings"

	"github.com/timoschenko/dmltools/pkg/dmlast"
)

// ExtractOptions configures AST symbol extraction.
type ExtractOptions struct {
	// EmitQualified emits additional qualified tag names (<scope>.<name>)
	// alongside unqualified tags.
	EmitQualified bool
}

type scopeEntry struct {
	kind            Kind
	name            string
	path            string
	tagIndices      []int
	inEachTemplates []string
}

type extractor struct {
	file          *dmlast.File
	filePath      string
	opts          ExtractOptions
	scopes        []scopeEntry
	tags          []Tag
	deviceTagSeen bool
}

func (e *extractor) currentScope() *scopeEntry {
	if len(e.scopes) == 0 {
		return nil
	}
	return &e.scopes[len(e.scopes)-1]
}

func (e *extractor) currentScopeKind() Kind {
	if s := e.currentScope(); s != nil {
		return s.kind
	}
	return 0
}

func (e *extractor) currentScopePath() string {
	if s := e.currentScope(); s != nil {
		return s.path
	}
	return ""
}

func (e *extractor) currentInEachTemplates() []string {
	if s := e.currentScope(); s != nil {
		return s.inEachTemplates
	}
	return nil
}

func (e *extractor) addCurrentScopeInherits(templates []string) {
	if len(templates) == 0 {
		return
	}
	for i := len(e.scopes) - 1; i >= 0; i-- {
		s := &e.scopes[i]
		if len(s.tagIndices) > 0 {
			for _, idx := range s.tagIndices {
				if idx >= 0 && idx < len(e.tags) {
					e.tags[idx].Inherits = append(
						e.tags[idx].Inherits,
						templates...,
					)
				}
			}
			return
		}
	}
}

func (e *extractor) pushScope(
	kind Kind,
	name string,
	inEachTemplates []string,
	tagIndices []int,
) {
	parentPath := e.currentScopePath()
	fullPath := name
	if parentPath != "" && name != "" {
		fullPath = parentPath + "." + name
	} else if parentPath != "" && name == "" {
		fullPath = parentPath
	}

	mergedInEach := inEachTemplates
	if len(inEachTemplates) == 0 && len(e.scopes) > 0 {
		// Inherit in-each templates from parent scope if any.
		mergedInEach = e.currentScope().inEachTemplates
	}

	e.scopes = append(e.scopes, scopeEntry{
		kind:            kind,
		name:            name,
		path:            fullPath,
		tagIndices:      tagIndices,
		inEachTemplates: mergedInEach,
	})
}

func (e *extractor) popScope() {
	if len(e.scopes) > 0 {
		e.scopes = e.scopes[:len(e.scopes)-1]
	}
}

func (e *extractor) emitTag(
	name string,
	span dmlast.Span,
	kind Kind,
	inherits []string,
	signature string,
) []int {
	if name == "" || name == "_" || !span.IsValid() {
		return nil
	}

	line, _ := e.file.Source.LineCol(span.Start)
	sourceLine := e.file.Source.LineText(line)

	scopeKind := e.currentScopeKind()
	scopePath := e.currentScopePath()

	allInherits := inherits
	if len(allInherits) == 0 {
		allInherits = e.currentInEachTemplates()
	}

	idx1 := len(e.tags)
	e.tags = append(e.tags, Tag{
		Name:       name,
		File:       e.filePath,
		Line:       line,
		SourceLine: sourceLine,
		Kind:       kind,
		ScopeKind:  scopeKind,
		ScopePath:  scopePath,
		Signature:  signature,
		Inherits:   allInherits,
	})

	indices := []int{idx1}
	if e.opts.EmitQualified && scopePath != "" {
		idx2 := len(e.tags)
		e.tags = append(e.tags, Tag{
			Name:       scopePath + "." + name,
			File:       e.filePath,
			Line:       line,
			SourceLine: sourceLine,
			Kind:       kind,
			ScopeKind:  scopeKind,
			ScopePath:  scopePath,
			Signature:  signature,
			Inherits:   allInherits,
		})
		indices = append(indices, idx2)
	}
	return indices
}

func identNames(ids []*dmlast.Ident) []string {
	if len(ids) == 0 {
		return nil
	}
	res := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != nil && id.Name != "" && !id.IsPlaceholder() {
			res = append(res, id.Name)
		}
	}
	return res
}

func formatMethodSignature(
	m *dmlast.MethodDecl,
	src *dmlast.Source,
) string {
	if m == nil {
		return "()"
	}

	params := make([]string, 0, len(m.Params))
	for _, p := range m.Params {
		if p == nil {
			continue
		}
		if p.Type == nil {
			if p.Name != nil && p.Name.Name != "" {
				params = append(params, p.Name.Name)
			}
			continue
		}
		typeStr := dmlast.FormatType(p.Type)
		if p.Name != nil && p.Name.Name != "" && !p.Name.IsPlaceholder() {
			params = append(params, typeStr+" "+p.Name.Name)
		} else if typeStr != "" {
			params = append(params, typeStr)
		} else if raw := src.Text(p.NodeSpan); raw != "" {
			params = append(params, raw)
		}
	}
	paramStr := "(" + strings.Join(params, ", ") + ")"

	if len(m.Results) == 0 {
		return paramStr
	}

	rets := make([]string, 0, len(m.Results))
	for _, r := range m.Results {
		if r == nil {
			continue
		}
		typeStr := dmlast.FormatType(r.Type)
		if r.Name != nil && r.Name.Name != "" && !r.Name.IsPlaceholder() {
			rets = append(rets, typeStr+" "+r.Name.Name)
		} else if typeStr != "" {
			rets = append(rets, typeStr)
		} else if raw := src.Text(r.NodeSpan); raw != "" {
			rets = append(rets, raw)
		}
	}

	if len(rets) == 0 {
		return paramStr
	}
	return paramStr + " -> (" + strings.Join(rets, ", ") + ")"
}

func objectKindToTagKind(k dmlast.ObjectKind) Kind {
	switch k {
	case dmlast.ObjectBank:
		return KindBank
	case dmlast.ObjectRegister:
		return KindRegister
	case dmlast.ObjectField:
		return KindField
	case dmlast.ObjectGroup:
		return KindGroup
	case dmlast.ObjectPort:
		return KindPort
	case dmlast.ObjectAttribute:
		return KindAttribute
	case dmlast.ObjectConnect:
		return KindConnect
	case dmlast.ObjectEvent:
		return KindEvent
	case dmlast.ObjectImplement:
		return KindImplement
	case dmlast.ObjectInterface:
		return KindInterface
	case dmlast.ObjectSubdevice:
		return KindSubdevice
	default:
		return KindBank
	}
}

func (e *extractor) processDecls(decls []dmlast.Decl) {
	for _, d := range decls {
		e.processDecl(d)
	}
}

func (e *extractor) processDecl(d dmlast.Decl) {
	if d == nil {
		return
	}
	switch node := d.(type) {
	case *dmlast.TemplateDecl:
		if node == nil || node.Name == nil {
			return
		}
		templates := identNames(node.Templates)
		indices := e.emitTag(
			node.Name.Name,
			node.Name.NodeSpan,
			KindTemplate,
			templates,
			"",
		)
		e.pushScope(KindTemplate, node.Name.Name, nil, indices)
		e.processDecls(node.Body)
		e.popScope()

	case *dmlast.ObjectDecl:
		if node == nil || node.Name == nil {
			return
		}
		kind := objectKindToTagKind(node.Kind)
		templates := identNames(node.Templates)
		indices := e.emitTag(
			node.Name.Name,
			node.Name.NodeSpan,
			kind,
			templates,
			"",
		)
		e.pushScope(kind, node.Name.Name, nil, indices)
		e.processDecls(node.Body)
		e.popScope()

	case *dmlast.ParamDecl:
		if node == nil || node.Name == nil {
			return
		}
		e.emitTag(node.Name.Name, node.Name.NodeSpan, KindParam, nil, "")
		if dmlast.IsCompositeType(node.Type) {
			e.pushScope(KindParam, node.Name.Name, nil, nil)
			e.processCompositeMembers(node.Type)
			e.popScope()
		}

	case *dmlast.MethodDecl:
		if node == nil || node.Name == nil || node.Name.IsPlaceholder() {
			return
		}
		sig := formatMethodSignature(node, e.file.Source)
		e.emitTag(node.Name.Name, node.Name.NodeSpan, KindMethod, nil, sig)

	case *dmlast.ConstantDecl:
		if node == nil || node.Name == nil {
			return
		}
		e.emitTag(node.Name.Name, node.Name.NodeSpan, KindConstant, nil, "")

	case *dmlast.LogGroupDecl:
		if node == nil || node.Name == nil {
			return
		}
		e.emitTag(node.Name.Name, node.Name.NodeSpan, KindLogGroup, nil, "")

	case *dmlast.HookDecl:
		if node == nil || node.Name == nil {
			return
		}
		e.emitTag(node.Name.Name, node.Name.NodeSpan, KindHook, nil, "")

	case *dmlast.VarDecl:
		if node == nil {
			return
		}
		e.processVarDecls(node.Vars, KindVariable)

	case *dmlast.TypedefDecl:
		if node == nil {
			return
		}
		e.emitTypeDecl(node.Var, KindTypedef, true)

	case *dmlast.ExternDecl:
		if node == nil {
			return
		}
		baseKind := KindExtern
		if node.IsTypedef {
			baseKind = KindTypedef
		}
		e.emitTypeDecl(node.Var, baseKind, node.IsTypedef)

	case *dmlast.InEachDecl:
		if node == nil {
			return
		}
		templates := identNames(node.Templates)
		// Attribute symbols inside 'in each' to their enclosing named scope
		// and record the 'in each' target templates in Inherits.
		e.pushScope(e.currentScopeKind(), "", templates, nil)
		e.processDecls(node.Body)
		e.popScope()

	case *dmlast.IfDecl:
		e.processIfDecl(node)

	case *dmlast.IsTemplateDecl:
		if node == nil {
			return
		}
		e.addCurrentScopeInherits(identNames(node.Templates))
	}
}

func (e *extractor) processVarDecls(vars []*dmlast.FieldVar, kind Kind) {
	for _, fv := range vars {
		if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() {
			continue
		}
		e.emitTag(fv.Name.Name, fv.Name.NodeSpan, kind, nil, "")
		if dmlast.IsCompositeType(fv.Type) {
			e.pushScope(kind, fv.Name.Name, nil, nil)
			e.processCompositeMembers(fv.Type)
			e.popScope()
		}
	}
}

func (e *extractor) emitTypeDecl(
	fv *dmlast.FieldVar,
	baseKind Kind,
	checkStruct bool,
) {
	if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() {
		return
	}
	kind := baseKind
	isComp := dmlast.IsCompositeType(fv.Type)
	if checkStruct && isComp {
		kind = KindStruct
	}
	e.emitTag(fv.Name.Name, fv.Name.NodeSpan, kind, nil, "")
	if isComp {
		e.pushScope(kind, fv.Name.Name, nil, nil)
		e.processCompositeMembers(fv.Type)
		e.popScope()
	}
}

func (e *extractor) processIfDecl(node *dmlast.IfDecl) {
	if node == nil {
		return
	}
	e.processDecls(node.Body)
	if node.ElseIf != nil {
		e.processIfDecl(node.ElseIf)
	}
	e.processDecls(node.Else)
}

func (e *extractor) processCompositeMembers(t dmlast.TypeExpr) {
	for _, fv := range dmlast.CompositeMembers(t) {
		if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() {
			continue
		}
		e.emitTag(fv.Name.Name, fv.Name.NodeSpan, KindMember, nil, "")
	}
}

// ExtractFileTags traverses a parsed DML AST and extracts all ctags symbols.
func ExtractFileTags(
	file *dmlast.File,
	filePath string,
	opts ExtractOptions,
) []Tag {
	if file == nil {
		return nil
	}

	e := &extractor{
		file:     file,
		filePath: filePath,
		opts:     opts,
	}

	if file.Device != nil && file.Device.Name != nil &&
		!file.Device.Name.IsPlaceholder() {
		name := file.Device.Name.Name
		indices := e.emitTag(
			name,
			file.Device.Name.NodeSpan,
			KindDevice,
			nil,
			"",
		)
		e.deviceTagSeen = true
		e.pushScope(KindDevice, name, nil, indices)
	}

	e.processDecls(file.Decls)

	if e.deviceTagSeen {
		e.popScope()
	}

	return e.tags
}
