// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package lsp

import (
	"context"
	"strings"

	"github.com/timoschenko/dmltools/pkg/dmlast"
	"go.lsp.dev/protocol"
)

// ComputeDocumentSymbols computes hierarchical LSP document symbols for the
// file identified by uriStr.
func ComputeDocumentSymbols(
	ctx context.Context,
	fsCache *FsCache,
	uriStr string,
) (protocol.DocumentSymbolSlice, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	symbols, err := fsCache.getOrComputeDocumentSymbols(uriStr)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if symbols == nil {
		return protocol.DocumentSymbolSlice{}, nil
	}
	return protocol.DocumentSymbolSlice(symbols), nil
}

func normalizeRange(r protocol.Range) protocol.Range {
	if positionLess(r.End, r.Start) {
		r.End = r.Start
	}
	return r
}

func ensureRangeContains(
	outer protocol.Range,
	inner protocol.Range,
) protocol.Range {
	if positionLess(inner.Start, outer.Start) {
		outer.Start = inner.Start
	}
	if positionLess(outer.End, inner.End) {
		outer.End = inner.End
	}
	return outer
}

func sanitizeDocumentSymbol(sym *protocol.DocumentSymbol) {
	if sym == nil {
		return
	}
	sym.Range = normalizeRange(sym.Range)
	sym.SelectionRange = normalizeRange(sym.SelectionRange)

	if sym.SelectionRange.Start == sym.SelectionRange.End &&
		sym.Range.Start != sym.Range.End {
		sym.SelectionRange = sym.Range
	} else {
		sym.Range = ensureRangeContains(sym.Range, sym.SelectionRange)
	}

	for i := range sym.Children {
		sanitizeDocumentSymbol(&sym.Children[i])
		sym.Range = ensureRangeContains(sym.Range, sym.Children[i].Range)
	}
}

// ExtractDocumentSymbols walks a parsed DML AST and extracts the document
// symbol hierarchy.
func ExtractDocumentSymbols(file *dmlast.File) []protocol.DocumentSymbol {
	if file == nil {
		return nil
	}
	if file.IsDML12() {
		return []protocol.DocumentSymbol{}
	}

	src := file.Source
	rootSymbols := make([]protocol.DocumentSymbol, 0)

	if dev := file.Device; dev != nil && dev.Name != nil &&
		!dev.Name.IsPlaceholder() && dev.Name.Name != "" {
		sym := protocol.DocumentSymbol{
			Name:           dev.Name.Name,
			Detail:         new("device"),
			Kind:           protocol.SymbolKindClass,
			Range:          toProtoRange(src, dev.NodeSpan),
			SelectionRange: toProtoRange(src, dev.Name.NodeSpan),
		}
		sanitizeDocumentSymbol(&sym)
		rootSymbols = append(rootSymbols, sym)
	}

	rootSymbols = append(rootSymbols, extractDocDecls(src, file.Decls)...)
	return rootSymbols
}

func extractDocDecls(
	src *dmlast.Source,
	decls []dmlast.Decl,
) []protocol.DocumentSymbol {
	symbols := make([]protocol.DocumentSymbol, 0, len(decls))
	for _, d := range decls {
		symbols = append(symbols, extractDocDecl(src, d)...)
	}
	return symbols
}

func extractDocDecl(
	src *dmlast.Source,
	d dmlast.Decl,
) []protocol.DocumentSymbol {
	if d == nil {
		return nil
	}
	switch node := d.(type) {
	case *dmlast.TemplateDecl:
		return extractDocTemplate(src, node)
	case *dmlast.InEachDecl:
		return extractDocInEach(src, node)
	case *dmlast.ObjectDecl:
		return extractDocObject(src, node)
	case *dmlast.ParamDecl:
		return extractDocParam(src, node)
	case *dmlast.MethodDecl:
		return extractDocMethod(src, node)
	case *dmlast.ConstantDecl:
		return extractDocConstant(src, node)
	case *dmlast.LogGroupDecl:
		return extractDocLogGroup(src, node)
	case *dmlast.HookDecl:
		return extractDocHook(src, node)
	case *dmlast.VarDecl:
		return extractDocVarDecl(src, node)
	case *dmlast.TypedefDecl:
		return extractDocTypedef(src, node)
	case *dmlast.ExternDecl:
		return extractDocExtern(src, node)
	case *dmlast.IfDecl:
		return extractDocIfDecl(src, node)
	}
	return nil
}

func extractDocTemplate(
	src *dmlast.Source,
	node *dmlast.TemplateDecl,
) []protocol.DocumentSymbol {
	if node == nil || node.Name == nil || node.Name.IsPlaceholder() ||
		node.Name.Name == "" {
		return nil
	}
	sym := protocol.DocumentSymbol{
		Name:           node.Name.Name,
		Detail:         new("template"),
		Kind:           protocol.SymbolKindInterface,
		Range:          toProtoRange(src, node.NodeSpan),
		SelectionRange: toProtoRange(src, node.Name.NodeSpan),
		Children:       extractDocDecls(src, node.Body),
	}
	sanitizeDocumentSymbol(&sym)
	return []protocol.DocumentSymbol{sym}
}

func extractDocInEach(
	src *dmlast.Source,
	node *dmlast.InEachDecl,
) []protocol.DocumentSymbol {
	if node == nil {
		return nil
	}
	name, nameRange := formatDocInEachName(src, node)
	sym := protocol.DocumentSymbol{
		Name:           name,
		Detail:         new("in each"),
		Kind:           protocol.SymbolKindNamespace,
		Range:          toProtoRange(src, node.NodeSpan),
		SelectionRange: nameRange,
		Children:       extractDocDecls(src, node.Body),
	}
	sanitizeDocumentSymbol(&sym)
	return []protocol.DocumentSymbol{sym}
}

func formatDocInEachName(
	src *dmlast.Source,
	node *dmlast.InEachDecl,
) (string, protocol.Range) {
	if !node.TemplatesSpan.IsValid() {
		return "in each", toProtoRange(src, node.NodeSpan)
	}
	nameRange := toProtoRange(src, node.TemplatesSpan)
	names := make([]string, 0, len(node.Templates))
	for _, oid := range node.Templates {
		if oid != nil && oid.Name != "" {
			names = append(names, oid.Name)
		}
	}
	if node.Paren || len(names) > 1 {
		return "in each (" + strings.Join(names, ", ") + ")", nameRange
	}
	if len(names) == 1 {
		return "in each " + names[0], nameRange
	}
	return "in each " + src.Text(node.TemplatesSpan), nameRange
}

func extractDocObject(
	src *dmlast.Source,
	node *dmlast.ObjectDecl,
) []protocol.DocumentSymbol {
	if node == nil || node.Name == nil || node.Name.IsPlaceholder() ||
		node.Name.Name == "" {
		return nil
	}
	sym := protocol.DocumentSymbol{
		Name:           node.Name.Name,
		Detail:         new(node.Kind.String()),
		Kind:           protocol.SymbolKindClass,
		Range:          toProtoRange(src, node.NodeSpan),
		SelectionRange: toProtoRange(src, node.Name.NodeSpan),
		Children:       extractDocDecls(src, node.Body),
	}
	sanitizeDocumentSymbol(&sym)
	return []protocol.DocumentSymbol{sym}
}

func extractDocParam(
	src *dmlast.Source,
	node *dmlast.ParamDecl,
) []protocol.DocumentSymbol {
	if node == nil || node.Name == nil || node.Name.IsPlaceholder() ||
		node.Name.Name == "" {
		return nil
	}
	var children []protocol.DocumentSymbol
	if dmlast.IsCompositeType(node.Type) {
		children = extractDocCompositeMembers(src, node.Type)
	}
	sym := protocol.DocumentSymbol{
		Name:           node.Name.Name,
		Detail:         new("param"),
		Kind:           protocol.SymbolKindProperty,
		Range:          toProtoRange(src, node.NodeSpan),
		SelectionRange: toProtoRange(src, node.Name.NodeSpan),
		Children:       children,
	}
	sanitizeDocumentSymbol(&sym)
	return []protocol.DocumentSymbol{sym}
}

func extractDocMethod(
	src *dmlast.Source,
	node *dmlast.MethodDecl,
) []protocol.DocumentSymbol {
	if node == nil || node.Name == nil || node.Name.IsPlaceholder() ||
		node.Name.Name == "" {
		return nil
	}
	sym := protocol.DocumentSymbol{
		Name:           node.Name.Name,
		Detail:         new("method"),
		Kind:           protocol.SymbolKindMethod,
		Range:          toProtoRange(src, node.NodeSpan),
		SelectionRange: toProtoRange(src, node.Name.NodeSpan),
	}
	sanitizeDocumentSymbol(&sym)
	return []protocol.DocumentSymbol{sym}
}

func extractDocConstant(
	src *dmlast.Source,
	node *dmlast.ConstantDecl,
) []protocol.DocumentSymbol {
	if node == nil || node.Name == nil || node.Name.IsPlaceholder() ||
		node.Name.Name == "" {
		return nil
	}
	sym := protocol.DocumentSymbol{
		Name:           node.Name.Name,
		Detail:         new("constant"),
		Kind:           protocol.SymbolKindConstant,
		Range:          toProtoRange(src, node.NodeSpan),
		SelectionRange: toProtoRange(src, node.Name.NodeSpan),
	}
	sanitizeDocumentSymbol(&sym)
	return []protocol.DocumentSymbol{sym}
}

func extractDocLogGroup(
	src *dmlast.Source,
	node *dmlast.LogGroupDecl,
) []protocol.DocumentSymbol {
	if node == nil || node.Name == nil || node.Name.IsPlaceholder() ||
		node.Name.Name == "" {
		return nil
	}
	sym := protocol.DocumentSymbol{
		Name:           node.Name.Name,
		Detail:         new("loggroup"),
		Kind:           protocol.SymbolKindEnumMember,
		Range:          toProtoRange(src, node.NodeSpan),
		SelectionRange: toProtoRange(src, node.Name.NodeSpan),
	}
	sanitizeDocumentSymbol(&sym)
	return []protocol.DocumentSymbol{sym}
}

func extractDocHook(
	src *dmlast.Source,
	node *dmlast.HookDecl,
) []protocol.DocumentSymbol {
	if node == nil || node.Name == nil || node.Name.IsPlaceholder() ||
		node.Name.Name == "" {
		return nil
	}
	sym := protocol.DocumentSymbol{
		Name:           node.Name.Name,
		Detail:         new("hook"),
		Kind:           protocol.SymbolKindEvent,
		Range:          toProtoRange(src, node.NodeSpan),
		SelectionRange: toProtoRange(src, node.Name.NodeSpan),
	}
	sanitizeDocumentSymbol(&sym)
	return []protocol.DocumentSymbol{sym}
}

func extractDocVarDecl(
	src *dmlast.Source,
	node *dmlast.VarDecl,
) []protocol.DocumentSymbol {
	if node == nil {
		return nil
	}
	detail := "session"
	if node.Storage == dmlast.StorageSaved {
		detail = "saved"
	}
	stmtRange := toProtoRange(src, node.NodeSpan)
	var symbols []protocol.DocumentSymbol
	for _, fv := range node.Vars {
		if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() ||
			fv.Name.Name == "" {
			continue
		}
		kind := protocol.SymbolKindVariable
		var children []protocol.DocumentSymbol
		if fv.IsFunc {
			kind = protocol.SymbolKindFunction
		} else if dmlast.IsCompositeType(fv.Type) {
			kind = protocol.SymbolKindStruct
			children = extractDocCompositeMembers(src, fv.Type)
		}
		sym := protocol.DocumentSymbol{
			Name:           fv.Name.Name,
			Detail:         new(detail),
			Kind:           kind,
			Range:          stmtRange,
			SelectionRange: toProtoRange(src, fv.Name.NodeSpan),
			Children:       children,
		}
		sanitizeDocumentSymbol(&sym)
		symbols = append(symbols, sym)
	}
	return symbols
}

func extractDocTypedef(
	src *dmlast.Source,
	node *dmlast.TypedefDecl,
) []protocol.DocumentSymbol {
	if node == nil {
		return nil
	}
	fv := node.Var
	if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() ||
		fv.Name.Name == "" {
		return nil
	}
	kind := protocol.SymbolKindTypeParameter
	var children []protocol.DocumentSymbol
	if dmlast.IsCompositeType(fv.Type) {
		kind = protocol.SymbolKindStruct
		children = extractDocCompositeMembers(src, fv.Type)
	}
	sym := protocol.DocumentSymbol{
		Name:           fv.Name.Name,
		Detail:         new("typedef"),
		Kind:           kind,
		Range:          toProtoRange(src, node.NodeSpan),
		SelectionRange: toProtoRange(src, fv.Name.NodeSpan),
		Children:       children,
	}
	sanitizeDocumentSymbol(&sym)
	return []protocol.DocumentSymbol{sym}
}

func extractDocExtern(
	src *dmlast.Source,
	node *dmlast.ExternDecl,
) []protocol.DocumentSymbol {
	if node == nil {
		return nil
	}
	fv := node.Var
	if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() ||
		fv.Name.Name == "" {
		return nil
	}
	detail := "extern"
	kind := protocol.SymbolKindVariable
	var children []protocol.DocumentSymbol
	if node.IsTypedef {
		detail = "extern typedef"
		kind = protocol.SymbolKindTypeParameter
		if dmlast.IsCompositeType(fv.Type) {
			kind = protocol.SymbolKindStruct
			children = extractDocCompositeMembers(src, fv.Type)
		}
	} else if fv.IsFunc {
		kind = protocol.SymbolKindFunction
	} else if dmlast.IsCompositeType(fv.Type) {
		kind = protocol.SymbolKindStruct
		children = extractDocCompositeMembers(src, fv.Type)
	}
	sym := protocol.DocumentSymbol{
		Name:           fv.Name.Name,
		Detail:         new(detail),
		Kind:           kind,
		Range:          toProtoRange(src, node.NodeSpan),
		SelectionRange: toProtoRange(src, fv.Name.NodeSpan),
		Children:       children,
	}
	sanitizeDocumentSymbol(&sym)
	return []protocol.DocumentSymbol{sym}
}

func extractDocIfDecl(
	src *dmlast.Source,
	node *dmlast.IfDecl,
) []protocol.DocumentSymbol {
	if node == nil {
		return nil
	}
	var symbols []protocol.DocumentSymbol
	symbols = append(symbols, extractDocDecls(src, node.Body)...)
	if node.ElseIf != nil {
		symbols = append(symbols, extractDocIfDecl(src, node.ElseIf)...)
	}
	symbols = append(symbols, extractDocDecls(src, node.Else)...)
	return symbols
}

func extractDocCompositeMembers(
	src *dmlast.Source,
	t dmlast.TypeExpr,
) []protocol.DocumentSymbol {
	fields := dmlast.CompositeMembers(t)
	if len(fields) == 0 {
		return nil
	}
	symbols := make([]protocol.DocumentSymbol, 0, len(fields))
	for _, fv := range fields {
		if fv == nil || fv.Name == nil || fv.Name.IsPlaceholder() ||
			fv.Name.Name == "" {
			continue
		}
		detail := dmlast.FormatFieldType(fv.Type)
		kind := protocol.SymbolKindField
		var children []protocol.DocumentSymbol
		if dmlast.IsCompositeType(fv.Type) {
			kind = protocol.SymbolKindStruct
			children = extractDocCompositeMembers(src, fv.Type)
		}
		sym := protocol.DocumentSymbol{
			Name:           fv.Name.Name,
			Detail:         new(detail),
			Kind:           kind,
			Range:          toProtoRange(src, fv.NodeSpan),
			SelectionRange: toProtoRange(src, fv.Name.NodeSpan),
			Children:       children,
		}
		sanitizeDocumentSymbol(&sym)
		symbols = append(symbols, sym)
	}
	return symbols
}
